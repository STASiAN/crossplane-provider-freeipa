package clients

import (
	"context"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"net/netip"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	"github.com/pkg/errors"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/crossplane/upjet/v2/pkg/terraform"

	tfprovider "github.com/rework-space-com/terraform-provider-freeipa/freeipa"

	clusterv1beta1 "github.com/STASiAN/crossplane-provider-freeipa/apis/cluster/v1beta1"
	namespacedv1beta1 "github.com/STASiAN/crossplane-provider-freeipa/apis/namespaced/v1beta1"
)

const (
	// error messages
	errNoProviderConfig     = "no providerConfigRef provided"
	errGetProviderConfig    = "cannot get referenced ProviderConfig"
	errTrackUsage           = "cannot track ProviderConfig usage"
	errExtractCredentials   = "cannot extract credentials"
	errUnmarshalCredentials = "cannot unmarshal freeipa credentials as JSON"
	errWriteCACertificate   = "cannot write the CA certificate to a file"
	errRequiredKey          = "credentials must hold a non-empty string %q"
	errHost                 = "credentials \"host\" must be a hostname or an IP address with an optional port"
	errInsecure             = "credentials \"insecure\" must be a boolean"
	errCACertificateNotPEM  = "credentials \"ca_certificate\" must be the PEM content of the CA certificate, not a path"
	errCACertificateTooBig  = "credentials \"ca_certificate\" is larger than 1 MiB"
	errCACertificateInvalid = "credentials \"ca_certificate\" holds no valid PEM certificate"

	// FreeIPA Terraform provider configuration attribute names.
	keyHost          = "host"
	keyUsername      = "username"
	keyPassword      = "password"
	keyInsecure      = "insecure"
	keyCACertificate = "ca_certificate"

	pemPrefix = "-----BEGIN"

	// maxCACertificateSize bounds the CA bundle taken from the credentials.
	maxCACertificateSize = 1 << 20
)

// hostnameRE matches a hostname and, with it, an IPv4 address.
var hostnameRE = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9-]{0,61}[A-Za-z0-9])?(\.[A-Za-z0-9]([A-Za-z0-9-]{0,61}[A-Za-z0-9])?)*$`)

// TerraformSetupBuilder builds Terraform a terraform.SetupFn function which
// returns Terraform provider setup configuration
func TerraformSetupBuilder(version, providerSource, providerVersion string) terraform.SetupFn {
	return func(ctx context.Context, client client.Client, mg resource.Managed) (terraform.Setup, error) {
		ps := terraform.Setup{
			Version: version,
			Requirement: terraform.ProviderRequirement{
				Source:  providerSource,
				Version: providerVersion,
			},
		}

		pcSpec, err := resolveProviderConfig(ctx, client, mg)
		if err != nil {
			return terraform.Setup{}, errors.Wrap(err, "cannot resolve provider config")
		}

		data, err := resource.CommonCredentialExtractor(ctx, pcSpec.Credentials.Source, client, pcSpec.Credentials.CommonCredentialSelectors)
		if err != nil {
			return ps, errors.Wrap(err, errExtractCredentials)
		}
		creds := map[string]any{}
		if err := json.Unmarshal(data, &creds); err != nil {
			return ps, errors.Wrap(err, errUnmarshalCredentials)
		}

		ps.Configuration, err = providerConfiguration(creds, os.TempDir())
		if err != nil {
			return ps, err
		}
		// A fresh instance per setup: upjet configures it with this
		// ProviderConfig's credentials.
		ps.FrameworkProvider = tfprovider.New(providerVersion)()
		return ps, nil
	}
}

// providerConfiguration maps the credentials to the FreeIPA Terraform provider
// configuration. The credentials are written by whoever may create a
// ProviderConfig, so nothing in them is trusted.
//
// Every attribute is set to a non-null value: the Terraform provider falls
// back to the FREEIPA_* environment variables of the provider pod for each
// attribute that is null, which would let a ProviderConfig send the pod's own
// username and password to a host of its choosing.
//
// The Terraform provider reads `ca_certificate` from a file without a size
// limit, so only PEM content is accepted and written to a file under dir; a
// path would make the pod read any of its files, e.g. /dev/zero.
func providerConfiguration(creds map[string]any, dir string) (map[string]any, error) {
	cfg := map[string]any{}
	for _, k := range []string{keyHost, keyUsername, keyPassword} {
		v, ok := creds[k].(string)
		if !ok || v == "" {
			return nil, errors.Errorf(errRequiredKey, k)
		}
		cfg[k] = v
	}
	if !validHost(cfg[keyHost].(string)) { //nolint:forcetypeassert // set to a string above
		return nil, errors.New(errHost)
	}

	switch v := creds[keyInsecure].(type) {
	case nil:
		cfg[keyInsecure] = false
	case bool:
		cfg[keyInsecure] = v
	case string:
		// insecure may be given as a string, e.g. from a Secret's stringData.
		cfg[keyInsecure] = strings.EqualFold(strings.TrimSpace(v), "true")
	default:
		return nil, errors.New(errInsecure)
	}

	path, err := caCertificatePath(creds[keyCACertificate], dir)
	if err != nil {
		return nil, err
	}
	cfg[keyCACertificate] = path
	return cfg, nil
}

// caCertificatePath checks the `ca_certificate` of the credentials and returns
// the path of the file it is written to. It is empty without a certificate,
// which makes the Terraform provider use the system trust store.
func caCertificatePath(v any, dir string) (string, error) {
	if v == nil {
		return "", nil
	}
	pem, ok := v.(string)
	if !ok {
		return "", errors.New(errCACertificateNotPEM)
	}
	if pem == "" {
		return "", nil
	}
	if err := checkCACertificate(pem); err != nil {
		return "", err
	}
	path, err := writeCACertificate(pem, dir)
	return path, errors.Wrap(err, errWriteCACertificate)
}

// validHost reports whether host is a hostname, an IPv4 address or a
// bracketed IPv6 address, optionally followed by a port. The Terraform
// provider puts the host into "https://<host>/ipa/..." as is, so anything
// else could add user info, a path or a query to the URL.
func validHost(host string) bool {
	if rest, ok := strings.CutPrefix(host, "["); ok {
		return validBracketedHost(rest)
	}
	name, port, hasPort := strings.Cut(host, ":")
	if hasPort && !validPort(port) {
		return false
	}
	return len(name) <= 253 && hostnameRE.MatchString(name)
}

// validBracketedHost reports whether rest, the part of a host after its
// opening bracket, is an IPv6 address without a zone, the closing bracket
// and an optional port.
func validBracketedHost(rest string) bool {
	addr, port, ok := strings.Cut(rest, "]")
	if !ok {
		return false
	}
	ip, err := netip.ParseAddr(addr)
	if err != nil || !ip.Is6() || ip.Zone() != "" {
		return false
	}
	if port == "" {
		return true
	}
	return strings.HasPrefix(port, ":") && validPort(port[1:])
}

func validPort(port string) bool {
	// ParseUint takes no sign.
	n, err := strconv.ParseUint(port, 10, 16)
	return err == nil && n > 0
}

// checkCACertificate returns an error unless v is PEM content of a sane size
// with at least one certificate in it. The errors do not quote the value.
func checkCACertificate(v string) error {
	if len(v) > maxCACertificateSize {
		return errors.New(errCACertificateTooBig)
	}
	if !strings.HasPrefix(strings.TrimSpace(v), pemPrefix) {
		return errors.New(errCACertificateNotPEM)
	}
	if !x509.NewCertPool().AppendCertsFromPEM([]byte(v)) {
		return errors.New(errCACertificateInvalid)
	}
	return nil
}

// writeCACertificate writes the PEM content to a file named after its digest,
// so ProviderConfigs with different CAs do not overwrite each other's file.
func writeCACertificate(pem, dir string) (string, error) {
	sum := sha256.Sum256([]byte(pem))
	path := filepath.Join(dir, "freeipa-ca-"+hex.EncodeToString(sum[:])+".pem")
	if b, err := os.ReadFile(path); err == nil && string(b) == pem { //nolint:gosec // the path is built from a digest
		return path, nil
	}
	tmp, err := os.CreateTemp(dir, "freeipa-ca-*.tmp")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name()) //nolint:errcheck // removed after the rename anyway
	if _, err := tmp.WriteString(pem); err != nil {
		_ = tmp.Close()
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	return path, os.Rename(tmp.Name(), path)
}

func toSharedPCSpec(pc *clusterv1beta1.ProviderConfig) (*namespacedv1beta1.ProviderConfigSpec, error) {
	if pc == nil {
		return nil, nil
	}
	data, err := json.Marshal(pc.Spec)
	if err != nil {
		return nil, err
	}

	var mSpec namespacedv1beta1.ProviderConfigSpec
	err = json.Unmarshal(data, &mSpec)
	return &mSpec, err
}

func resolveProviderConfig(ctx context.Context, crClient client.Client, mg resource.Managed) (*namespacedv1beta1.ProviderConfigSpec, error) {
	switch managed := mg.(type) {
	case resource.LegacyManaged: //nolint:staticcheck // still handling cluster-scoped behavior
		return resolveLegacy(ctx, crClient, managed)
	case resource.ModernManaged:
		return resolveModern(ctx, crClient, managed)
	default:
		return nil, errors.New("resource is not a managed resource")
	}
}

func resolveLegacy(ctx context.Context, client client.Client, mg resource.LegacyManaged) (*namespacedv1beta1.ProviderConfigSpec, error) { //nolint:staticcheck // still handling cluster-scoped behavior
	configRef := mg.GetProviderConfigReference()
	if configRef == nil {
		return nil, errors.New(errNoProviderConfig)
	}
	pc := &clusterv1beta1.ProviderConfig{}
	if err := client.Get(ctx, types.NamespacedName{Name: configRef.Name}, pc); err != nil {
		return nil, errors.Wrap(err, errGetProviderConfig)
	}

	t := resource.NewLegacyProviderConfigUsageTracker(client, &clusterv1beta1.ProviderConfigUsage{})
	if err := t.Track(ctx, mg); err != nil {
		return nil, errors.Wrap(err, errTrackUsage)
	}

	return toSharedPCSpec(pc)
}

func resolveModern(ctx context.Context, crClient client.Client, mg resource.ModernManaged) (*namespacedv1beta1.ProviderConfigSpec, error) {
	configRef := mg.GetProviderConfigReference()
	if configRef == nil {
		return nil, errors.New(errNoProviderConfig)
	}

	pcRuntimeObj, err := crClient.Scheme().New(namespacedv1beta1.SchemeGroupVersion.WithKind(configRef.Kind))
	if err != nil {
		return nil, errors.Wrap(err, "unknown GVK for ProviderConfig")
	}
	pcObj, ok := pcRuntimeObj.(client.Object)
	if !ok {
		// This indicates a programming error, types are not properly generated
		return nil, errors.New(" is not an Object")
	}

	// Namespace will be ignored if the PC is a cluster-scoped type
	if err := crClient.Get(ctx, types.NamespacedName{Name: configRef.Name, Namespace: mg.GetNamespace()}, pcObj); err != nil {
		return nil, errors.Wrap(err, errGetProviderConfig)
	}

	var pcSpec namespacedv1beta1.ProviderConfigSpec
	pcu := &namespacedv1beta1.ProviderConfigUsage{}
	switch pc := pcObj.(type) {
	case *namespacedv1beta1.ProviderConfig:
		pcSpec = pc.Spec
		if err := checkNamespacedSource(pcSpec.Credentials.Source); err != nil {
			return nil, err
		}
		if pcSpec.Credentials.SecretRef != nil {
			pcSpec.Credentials.SecretRef.Namespace = mg.GetNamespace()
		}
	case *namespacedv1beta1.ClusterProviderConfig:
		pcSpec = pc.Spec
	default:
		return nil, errors.New("unknown provider config type")
	}
	t := resource.NewProviderConfigUsageTracker(crClient, pcu)
	if err := t.Track(ctx, mg); err != nil {
		return nil, errors.Wrap(err, errTrackUsage)
	}
	return &pcSpec, nil
}
