package clients

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"math/big"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	fwprovider "github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"

	tfprovider "github.com/rework-space-com/terraform-provider-freeipa/freeipa"
)

// testCACertificate returns a self-signed CA certificate as PEM.
func testCACertificate(t *testing.T) string {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "test CA"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
}

// testCreds returns the required credentials with the overrides applied; a
// nil override removes the key.
func testCreds(overrides map[string]any) map[string]any {
	creds := map[string]any{
		"host":     "ipa.example.com",
		"username": "admin",
		"password": "secret",
	}
	for k, v := range overrides {
		if v == nil {
			delete(creds, k)
			continue
		}
		creds[k] = v
	}
	return creds
}

func TestProviderConfiguration(t *testing.T) {
	pem := testCACertificate(t)
	dir := t.TempDir()

	got, err := providerConfiguration(testCreds(map[string]any{
		"insecure":       "true",
		"ca_certificate": pem,
		"unknown":        "ignored",
	}), dir)
	if err != nil {
		t.Fatal(err)
	}
	path, _ := got["ca_certificate"].(string)
	if filepath.Dir(path) != dir {
		t.Fatalf("CA certificate written to %q, want a file under %q", path, dir)
	}
	// "freeipa-ca-" + the whole SHA-256 in hex + ".pem"
	if n := len(filepath.Base(path)); n != len("freeipa-ca-")+64+len(".pem") {
		t.Errorf("CA certificate file name %q is not built from the full digest", filepath.Base(path))
	}
	b, err := os.ReadFile(path) //nolint:gosec // test file
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != pem {
		t.Errorf("CA certificate file holds %q", b)
	}
	want := map[string]any{
		"host":           "ipa.example.com",
		"username":       "admin",
		"password":       "secret",
		"insecure":       true,
		"ca_certificate": path,
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("-want +got:\n%s", diff)
	}

	// The same content maps to the same file.
	again, err := providerConfiguration(testCreds(map[string]any{"ca_certificate": pem}), dir)
	if err != nil {
		t.Fatal(err)
	}
	if again["ca_certificate"] != path {
		t.Errorf("got %v, want %s", again["ca_certificate"], path)
	}
}

// Every attribute is set even when the credentials leave the optional ones
// out, so that the Terraform provider never falls back to the environment.
func TestProviderConfigurationDefaults(t *testing.T) {
	want := map[string]any{
		"host":           "ipa.example.com",
		"username":       "admin",
		"password":       "secret",
		"insecure":       false,
		"ca_certificate": "",
	}
	for name, overrides := range map[string]map[string]any{
		"Absent":             nil,
		"EmptyCACertificate": {"ca_certificate": ""},
		"InsecureBool":       {"insecure": false},
		"InsecureString":     {"insecure": " False "},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := providerConfiguration(testCreds(overrides), t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("-want +got:\n%s", diff)
			}
		})
	}
}

func TestProviderConfigurationErrors(t *testing.T) {
	const garbage = "-----BEGIN CERTIFICATE-----\nnot a certificate\n-----END CERTIFICATE-----\n"

	cases := map[string]struct {
		overrides map[string]any
		want      string
		// secret must not show up in the error.
		secret string
	}{
		"NoHost":             {overrides: map[string]any{"host": nil}, want: `"host"`},
		"NoUsername":         {overrides: map[string]any{"username": nil}, want: `"username"`},
		"NoPassword":         {overrides: map[string]any{"password": nil}, want: `"password"`},
		"EmptyHost":          {overrides: map[string]any{"host": ""}, want: `"host"`},
		"EmptyUsername":      {overrides: map[string]any{"username": ""}, want: `"username"`},
		"EmptyPassword":      {overrides: map[string]any{"password": ""}, want: `"password"`},
		"PasswordNotString":  {overrides: map[string]any{"password": 12345.0}, want: `"password"`, secret: "12345"},
		"InsecureNotBool":    {overrides: map[string]any{"insecure": 1.0}, want: errInsecure},
		"CAPathDevZero":      {overrides: map[string]any{"ca_certificate": "/dev/zero"}, want: errCACertificateNotPEM, secret: "/dev/zero"},
		"CAPathPasswd":       {overrides: map[string]any{"ca_certificate": "/etc/passwd"}, want: errCACertificateNotPEM, secret: "/etc/passwd"},
		"CAWhitespace":       {overrides: map[string]any{"ca_certificate": " \n"}, want: errCACertificateNotPEM},
		"CANotString":        {overrides: map[string]any{"ca_certificate": true}, want: errCACertificateNotPEM},
		"CAGarbage":          {overrides: map[string]any{"ca_certificate": garbage}, want: errCACertificateInvalid, secret: "not a certificate"},
		"CAPrefixOnly":       {overrides: map[string]any{"ca_certificate": "-----BEGIN"}, want: errCACertificateInvalid},
		"CATooBig":           {overrides: map[string]any{"ca_certificate": "-----BEGIN" + strings.Repeat("A", maxCACertificateSize)}, want: errCACertificateTooBig},
		"HostWithPath":       {overrides: map[string]any{"host": "evil.example.com/steal"}, want: errHost, secret: "evil.example.com"},
		"HostWithUserInfo":   {overrides: map[string]any{"host": "ipa.example.com@evil.example.com"}, want: errHost, secret: "evil.example.com"},
		"HostWithScheme":     {overrides: map[string]any{"host": "https://ipa.example.com"}, want: errHost},
		"HostWithQuery":      {overrides: map[string]any{"host": "ipa.example.com?x=1"}, want: errHost},
		"HostWithFragment":   {overrides: map[string]any{"host": "ipa.example.com#x"}, want: errHost},
		"HostWithSpace":      {overrides: map[string]any{"host": "ipa.example.com "}, want: errHost},
		"HostWithNewline":    {overrides: map[string]any{"host": "ipa.example.com\nx"}, want: errHost},
		"HostWithBackslash":  {overrides: map[string]any{"host": `ipa.example.com\x`}, want: errHost},
		"HostBadPort":        {overrides: map[string]any{"host": "ipa.example.com:99999"}, want: errHost},
		"HostEmptyPort":      {overrides: map[string]any{"host": "ipa.example.com:"}, want: errHost},
		"HostBareIPv6":       {overrides: map[string]any{"host": "2001:db8::1"}, want: errHost},
		"HostIPv6Zone":       {overrides: map[string]any{"host": "[fe80::1%eth0]"}, want: errHost},
		"HostBracketedIPv4":  {overrides: map[string]any{"host": "[192.0.2.1]"}, want: errHost},
		"HostIPv6TrailingAt": {overrides: map[string]any{"host": "[2001:db8::1]@evil"}, want: errHost},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			cfg, err := providerConfiguration(testCreds(tc.overrides), dir)
			if err == nil {
				t.Fatalf("got %v, want an error", cfg)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("got error %q, want it to contain %q", err, tc.want)
			}
			if tc.secret != "" && strings.Contains(err.Error(), tc.secret) {
				t.Errorf("error %q quotes the value", err)
			}
			if entries, _ := os.ReadDir(dir); len(entries) != 0 {
				t.Errorf("%d file(s) written for rejected credentials", len(entries))
			}
		})
	}
}

func TestValidHost(t *testing.T) {
	for _, host := range []string{
		"ipa.example.com",
		"ipa.example.com:8443",
		"IPA-1.example.com",
		"localhost",
		"192.0.2.1",
		"192.0.2.1:443",
		"[2001:db8::1]",
		"[2001:db8::1]:443",
	} {
		if !validHost(host) {
			t.Errorf("validHost(%q) = false, want true", host)
		}
	}
}

// The Terraform provider must not read the FREEIPA_* environment of the pod
// for any attribute once it is given the configuration built here.
func TestProviderConfigurationIgnoresEnvironment(t *testing.T) {
	t.Setenv("FREEIPA_HOST", "env.example.com")
	t.Setenv("FREEIPA_USERNAME", "env-user")
	t.Setenv("FREEIPA_PASSWORD", "env-password")
	t.Setenv("FREEIPA_INSECURE", "true")
	t.Setenv("FREEIPA_CA_CERT", "/dev/zero")

	cfg, err := providerConfiguration(testCreds(nil), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	// Configure the provider the way upjet does: through JSON.
	ctx := context.Background()
	p := tfprovider.New("test")()
	var schemaResp fwprovider.SchemaResponse
	p.Schema(ctx, fwprovider.SchemaRequest{}, &schemaResp)
	b, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	tfType := schemaResp.Schema.Type().TerraformType(ctx)
	raw, err := tftypes.ValueFromJSONWithOpts(b, tfType, tftypes.ValueFromJSONOpts{IgnoreUndefinedAttributes: true})
	if err != nil {
		t.Fatal(err)
	}
	var resp fwprovider.ConfigureResponse
	p.Configure(ctx, fwprovider.ConfigureRequest{Config: tfsdk.Config{Raw: raw, Schema: schemaResp.Schema}}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("cannot configure the Terraform provider: %v", resp.Diagnostics)
	}

	// The resolved model is of an unexported type.
	model := reflect.ValueOf(resp.ResourceData).Elem()
	got := map[string]string{}
	for i := range model.NumField() {
		got[model.Type().Field(i).Tag.Get("tfsdk")] = model.Field(i).Interface().(interface{ String() string }).String()
	}
	want := map[string]string{
		"host":           `"ipa.example.com"`,
		"username":       `"admin"`,
		"password":       `"secret"`,
		"insecure":       "false",
		"ca_certificate": `""`,
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("-want +got:\n%s", diff)
	}
}
