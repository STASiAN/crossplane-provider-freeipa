package config

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"strings"

	"github.com/crossplane/upjet/v2/pkg/config"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// idFunc derives the Terraform ID of a resource from its parameters.
type idFunc func(params map[string]any) string

// deterministicID is the external name configuration of FreeIPA resources.
// FreeIPA objects are identified by their names, and the Terraform provider
// builds every ID from the resource arguments. Most Read implementations look
// the object up by that ID, so the ID is derived from the parameters until the
// external name is known: the first observation then finds an existing object
// (and adopts it) or reports it missing, which leads to its creation. The
// external name is the Terraform ID afterwards.
func deterministicID(fn idFunc) config.ExternalName {
	e := config.IdentifierFromProvider
	e.GetIDFn = func(_ context.Context, externalName string, params map[string]any, _ map[string]any) (string, error) {
		if externalName != "" {
			return externalName, nil
		}
		return fn(params), nil
	}
	return e
}

// str returns the string parameter at key, or "" if it is not set.
func str(params map[string]any, key string) string {
	if v, ok := params[key].(string); ok {
		return v
	}
	return ""
}

// isSet reports whether the parameter at key is set.
func isSet(params map[string]any, key string) bool {
	v, ok := params[key]
	return ok && v != nil
}

// fromParam uses the given argument as the ID.
func fromParam(key string) idFunc {
	return func(params map[string]any) string {
		return str(params, key)
	}
}

// encodeSlash mirrors the Terraform provider's encoding of the parent object
// name in membership IDs.
func encodeSlash(s string) string {
	return strings.ReplaceAll(s, "/", "%2F")
}

// mode is one way of declaring a membership: either a single member argument
// whose value ends the ID, or member list arguments, in which case the
// `identifier` argument ends the ID.
type mode struct {
	code   string
	single string
	lists  []string
}

// membershipID builds the ID of a membership resource as
// <name>/<code>/<member or identifier>. As in the Terraform provider, a later
// mode wins when several are set, so list modes come last.
func membershipID(encode bool, modes ...mode) idFunc {
	return func(params map[string]any) string {
		name := str(params, "name")
		if encode {
			name = encodeSlash(name)
		}
		var id string
		for _, m := range modes {
			if m.single != "" && isSet(params, m.single) {
				id = fmt.Sprintf("%s/%s/%s", name, m.code, str(params, m.single))
			}
			for _, l := range m.lists {
				if isSet(params, l) {
					id = fmt.Sprintf("%s/%s/%s", name, m.code, str(params, "identifier"))
					break
				}
			}
		}
		return id
	}
}

// canonicalZoneName mirrors the Terraform provider's normalization of DNS
// zone names, which FreeIPA reports as absolute, lower-case names.
func canonicalZoneName(name string) string {
	n := strings.ToLower(name)
	if n != "" && !strings.HasSuffix(n, ".") {
		n += "."
	}
	return n
}

// dnsZoneID derives the zone ID FreeIPA assigns. A reverse zone is given as
// a network (`name_from_ip`), from which FreeIPA derives the zone name.
func dnsZoneID(params map[string]any) string {
	if v, ok := params["is_reverse_zone"].(bool); ok && v {
		return reverseZoneName(str(params, "zone_name"))
	}
	return canonicalZoneName(str(params, "zone_name"))
}

// reverseZoneName mirrors FreeIPA's name_from_ip: the reverse DNS name of the
// network address, without the labels covered by the host part.
func reverseZoneName(network string) string {
	ip, bits, ok := parseNetwork(network)
	if !ok {
		return canonicalZoneName(network)
	}
	var labels []string
	if v4 := ip.To4(); v4 != nil {
		for i := 3; i >= 0; i-- {
			labels = append(labels, strconv.Itoa(int(v4[i])))
		}
		labels = append(labels[4-bits/8:], "in-addr", "arpa")
	} else {
		const hex = "0123456789abcdef"
		ip = ip.To16()
		for i := 15; i >= 0; i-- {
			labels = append(labels, string(hex[ip[i]&0xf]), string(hex[ip[i]>>4]))
		}
		labels = append(labels[32-bits/4:], "ip6", "arpa")
	}
	return strings.Join(labels, ".") + "."
}

// parseNetwork parses an address or a network in CIDR notation; a bare
// address is a host network.
func parseNetwork(s string) (net.IP, int, bool) {
	if ip, n, err := net.ParseCIDR(s); err == nil {
		ones, _ := n.Mask.Size()
		return ip, ones, true
	}
	ip := net.ParseIP(s)
	if ip == nil {
		return nil, 0, false
	}
	if ip.To4() != nil {
		return ip, 32, true
	}
	return ip, 128, true
}

// dnsRecordID mirrors the Terraform provider's
// <zone>_<lower-case name>_<type>[_<set identifier>] record IDs.
func dnsRecordID(params map[string]any) string {
	vars := []string{str(params, "zone_name"), strings.ToLower(str(params, "name")), str(params, "type")}
	if isSet(params, "set_identifier") {
		vars = append(vars, str(params, "set_identifier"))
	}
	return strings.Join(vars, "_")
}

// readOnlyIfMissing is the external name configuration of resources whose Read
// keeps the prior state when the object is missing (freeipa_automemberadd*):
// they are looked up by name, and a state without an ID counts as missing
// through idStateEmpty.
var readOnlyIfMissing = config.IdentifierFromProvider

// dnsZoneNotFound treats the error diagnostic freeipa_dns_zone emits next to
// removing a missing zone from the state as "not found".
func dnsZoneNotFound(diags []*tfprotov6.Diagnostic) bool {
	for _, d := range diags {
		if d.Severity == tfprotov6.DiagnosticSeverityError && strings.HasPrefix(d.Detail, "DNS zone ") && strings.HasSuffix(d.Detail, " not found") {
			return true
		}
	}
	return false
}

// ExternalNameConfigs contains all external name configurations for this
// provider. This map also acts as the include list: every freeipa_* resource
// of the Terraform provider is listed here.
var ExternalNameConfigs = map[string]config.ExternalName{
	// identity
	"freeipa_user":       deterministicID(fromParam("name")),
	"freeipa_group":      deterministicID(fromParam("name")),
	"freeipa_sysaccount": deterministicID(fromParam("name")),
	"freeipa_user_group_membership": deterministicID(membershipID(false,
		mode{code: "u", single: "user"},
		mode{code: "g", single: "group"},
		mode{code: "e", single: "external_member"},
		mode{code: "m", lists: []string{"users", "groups", "external_members"}},
	)),

	// host
	"freeipa_host":      deterministicID(fromParam("name")),
	"freeipa_hostgroup": deterministicID(fromParam("name")),
	"freeipa_host_hostgroup_membership": deterministicID(membershipID(false,
		mode{code: "h", single: "host"},
		mode{code: "hg", single: "hostgroup"},
		mode{code: "m", lists: []string{"hosts", "hostgroups"}},
	)),

	// dns
	"freeipa_dns_zone":          dnsZoneExternalName(),
	"freeipa_dns_forward_zone":  deterministicID(func(p map[string]any) string { return canonicalZoneName(str(p, "zone_name")) }),
	"freeipa_dns_record":        deterministicID(dnsRecordID),
	"freeipa_dns_server":        deterministicID(fromParam("server_name")),
	"freeipa_dns_global_config": deterministicID(func(map[string]any) string { return "global" }),

	// hbac
	"freeipa_hbac_policy": deterministicID(fromParam("name")),
	"freeipa_hbac_policy_host_membership": deterministicID(membershipID(true,
		mode{code: "h", single: "host"},
		mode{code: "hg", single: "hostgroup"},
		mode{code: "mh", lists: []string{"hosts", "hostgroups"}},
	)),
	"freeipa_hbac_policy_service_membership": deterministicID(membershipID(true,
		mode{code: "s", single: "service"},
		mode{code: "sg", single: "servicegroup"},
		mode{code: "ms", lists: []string{"services", "servicegroups"}},
	)),
	"freeipa_hbac_policy_user_membership": deterministicID(membershipID(true,
		mode{code: "u", single: "user"},
		mode{code: "g", single: "group"},
		mode{code: "mu", lists: []string{"users", "groups"}},
	)),

	// sudo
	"freeipa_sudo_cmd":      deterministicID(fromParam("name")),
	"freeipa_sudo_cmdgroup": deterministicID(fromParam("name")),
	"freeipa_sudo_cmdgroup_membership": deterministicID(membershipID(true,
		mode{code: "sc", single: "sudocmd"},
		mode{code: "msc", lists: []string{"sudocmds"}},
	)),
	"freeipa_sudo_rule": deterministicID(fromParam("name")),
	"freeipa_sudo_rule_option": deterministicID(func(p map[string]any) string {
		return fmt.Sprintf("%s/sro/%s", encodeSlash(str(p, "name")), str(p, "option"))
	}),
	"freeipa_sudo_rule_allowcmd_membership": deterministicID(membershipID(true,
		mode{code: "srac", single: "sudocmd"},
		mode{code: "sracg", single: "sudocmd_group"},
		mode{code: "msrac", lists: []string{"sudocmds", "sudocmd_groups"}},
	)),
	"freeipa_sudo_rule_denycmd_membership": deterministicID(membershipID(true,
		mode{code: "srdc", single: "sudocmd"},
		mode{code: "srdcg", single: "sudocmd_group"},
		mode{code: "msrdc", lists: []string{"sudocmds", "sudocmd_groups"}},
	)),
	"freeipa_sudo_rule_host_membership": deterministicID(membershipID(true,
		mode{code: "srh", single: "host"},
		mode{code: "srhg", single: "hostgroup"},
		mode{code: "msrh", lists: []string{"hosts", "hostgroups"}},
	)),
	"freeipa_sudo_rule_user_membership": deterministicID(membershipID(true,
		mode{code: "sru", single: "user"},
		mode{code: "srug", single: "group"},
		mode{code: "msru", lists: []string{"users", "groups"}},
	)),
	"freeipa_sudo_rule_runasuser_membership": deterministicID(membershipID(true,
		mode{code: "srrau", single: "runasuser"},
		mode{code: "msrrau", lists: []string{"runasusers"}},
	)),
	"freeipa_sudo_rule_runasgroup_membership": deterministicID(membershipID(true,
		mode{code: "srraug", single: "runasgroup"},
		mode{code: "msrraug", lists: []string{"runasgroups"}},
	)),

	// automember
	"freeipa_automemberadd":           readOnlyIfMissing,
	"freeipa_automemberadd_condition": readOnlyIfMissing,
}

func dnsZoneExternalName() config.ExternalName {
	e := deterministicID(dnsZoneID)
	e.IsNotFoundDiagnosticFn = dnsZoneNotFound
	return e
}

// idStateEmpty reports a state without `id` as empty.
func idStateEmpty(_ context.Context, state tftypes.Value, _ rschema.Schema) (bool, error) {
	if state.IsNull() || !state.IsKnown() {
		return true, nil
	}
	var attrs map[string]tftypes.Value
	if err := state.As(&attrs); err != nil {
		return false, err
	}
	id, ok := attrs["id"]
	if !ok || id.IsNull() || !id.IsKnown() {
		return true, nil
	}
	var s string
	if err := id.As(&s); err != nil {
		return false, err
	}
	return s == "", nil
}

// ExternalNameConfigurations applies all external name configs listed in the
// table ExternalNameConfigs.
func ExternalNameConfigurations() config.ResourceOption {
	return func(r *config.Resource) {
		if e, ok := ExternalNameConfigs[r.Name]; ok {
			r.ExternalName = e
			// Every FreeIPA resource sets `id` once the object exists, so a
			// state without it never stands for an existing object.
			r.TerraformPluginFrameworkIsStateEmptyFn = idStateEmpty
		}
	}
}

// ExternalNameConfigured returns the list of all resources whose external name
// is configured manually.
func ExternalNameConfigured() []string {
	l := make([]string, len(ExternalNameConfigs))
	i := 0
	for name := range ExternalNameConfigs {
		// $ is added to match the exact string since the format is regex.
		l[i] = name + "$"
		i++
	}
	return l
}
