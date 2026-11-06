package config

import (
	"context"
	"testing"

	ujconfig "github.com/crossplane/upjet/v2/pkg/config"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

func TestProviderConfiguresEveryResource(t *testing.T) {
	for name, pc := range map[string]func() *ujconfig.Provider{
		"cluster":    GetProvider,
		"namespaced": GetProviderNamespaced,
	} {
		t.Run(name, func(t *testing.T) {
			resources := pc().Resources
			if len(resources) != len(ExternalNameConfigs) {
				t.Fatalf("got %d resources, want %d", len(resources), len(ExternalNameConfigs))
			}
			if len(groupKindMap) != len(ExternalNameConfigs) {
				t.Fatalf("got %d group/kind entries, want %d", len(groupKindMap), len(ExternalNameConfigs))
			}
			for tf, gk := range groupKindMap {
				r, ok := resources[tf]
				if !ok {
					t.Errorf("%s is not configured", tf)
					continue
				}
				if r.ShortGroup != gk.group || r.Kind != gk.kind {
					t.Errorf("%s: got %s/%s, want %s/%s", tf, r.ShortGroup, r.Kind, gk.group, gk.kind)
				}
			}
		})
	}
}

// TestEveryTerraformResourceIsConfigured guards against a Terraform provider
// upgrade adding resources that are silently left out.
func TestEveryTerraformResourceIsConfigured(t *testing.T) {
	pc := ujconfig.NewProvider([]byte(providerSchema), resourcePrefix, modulePath, []byte(providerMetadata),
		ujconfig.WithIncludeList([]string{".*"}))
	for name := range pc.Resources {
		if _, ok := ExternalNameConfigs[name]; !ok {
			t.Errorf("Terraform resource %s is not configured", name)
		}
	}
}

func TestReferences(t *testing.T) {
	resources := GetProviderNamespaced().Resources
	for res, want := range referenceMap {
		r, ok := resources[res]
		if !ok {
			t.Fatalf("resource %s is not configured", res)
		}
		if len(r.References) != len(want) {
			t.Errorf("%s: got %d references, want %d", res, len(r.References), len(want))
		}
		for arg, target := range want {
			if got := r.References[arg].TerraformName; got != target {
				t.Errorf("%s.%s: got reference to %q, want %q", res, arg, got, target)
			}
		}
	}
}

func TestDeterministicIDs(t *testing.T) {
	cases := map[string]struct {
		resource string
		params   map[string]any
		want     string
	}{
		"User": {
			resource: "freeipa_user",
			params:   map[string]any{"name": "jdoe", "first_name": "John"},
			want:     "jdoe",
		},
		"GroupMembershipUser": {
			resource: "freeipa_user_group_membership",
			params:   map[string]any{"name": "devs", "user": "jdoe"},
			want:     "devs/u/jdoe",
		},
		"GroupMembershipList": {
			resource: "freeipa_user_group_membership",
			params:   map[string]any{"name": "devs", "users": []any{"jdoe"}, "identifier": "core"},
			want:     "devs/m/core",
		},
		"HostGroupMembershipHostGroup": {
			resource: "freeipa_host_hostgroup_membership",
			params:   map[string]any{"name": "web", "hostgroup": "all"},
			want:     "web/hg/all",
		},
		"HBACPolicyHostMembershipList": {
			resource: "freeipa_hbac_policy_host_membership",
			params:   map[string]any{"name": "allow/ssh", "hostgroups": []any{"web"}, "identifier": "web"},
			want:     "allow%2Fssh/mh/web",
		},
		"SudoRuleAllowCommandGroup": {
			resource: "freeipa_sudo_rule_allowcmd_membership",
			params:   map[string]any{"name": "admins", "sudocmd_group": "all"},
			want:     "admins/sracg/all",
		},
		"SudoCommandGroupMembership": {
			resource: "freeipa_sudo_cmdgroup_membership",
			params:   map[string]any{"name": "pkg", "sudocmd": "/usr/bin/dnf"},
			want:     "pkg/sc//usr/bin/dnf",
		},
		"SudoRuleRunAsGroup": {
			resource: "freeipa_sudo_rule_runasgroup_membership",
			params:   map[string]any{"name": "ops", "runasgroups": []any{"wheel"}, "identifier": "x"},
			want:     "ops/msrraug/x",
		},
		"SudoRuleOption": {
			resource: "freeipa_sudo_rule_option",
			params:   map[string]any{"name": "ops", "option": "!authenticate"},
			want:     "ops/sro/!authenticate",
		},
		"DNSZone": {
			resource: "freeipa_dns_zone",
			params:   map[string]any{"zone_name": "Example.COM"},
			want:     "example.com.",
		},
		"DNSReverseZoneV4": {
			resource: "freeipa_dns_zone",
			params:   map[string]any{"zone_name": "192.168.10.0/24", "is_reverse_zone": true},
			want:     "10.168.192.in-addr.arpa.",
		},
		"DNSReverseZoneV6": {
			resource: "freeipa_dns_zone",
			params:   map[string]any{"zone_name": "2001:db8::/32", "is_reverse_zone": true},
			want:     "8.b.d.0.1.0.0.2.ip6.arpa.",
		},
		"DNSForwardZone": {
			resource: "freeipa_dns_forward_zone",
			params:   map[string]any{"zone_name": "corp.example"},
			want:     "corp.example.",
		},
		"DNSRecord": {
			resource: "freeipa_dns_record",
			params:   map[string]any{"zone_name": "example.com.", "name": "WWW", "type": "A"},
			want:     "example.com._www_A",
		},
		"DNSGlobalConfig": {
			resource: "freeipa_dns_global_config",
			params:   map[string]any{},
			want:     "global",
		},
		"Automember": {
			resource: "freeipa_automemberadd",
			params:   map[string]any{"name": "devs", "type": "group"},
			want:     "",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			e := ExternalNameConfigs[tc.resource]
			got, err := e.GetIDFn(context.Background(), "", tc.params, nil)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("got ID %q, want %q", got, tc.want)
			}
			got, err = e.GetIDFn(context.Background(), "known", tc.params, nil)
			if err != nil {
				t.Fatal(err)
			}
			if got != "known" {
				t.Errorf("got ID %q for a known external name", got)
			}
		})
	}
}

func TestDNSZoneNotFound(t *testing.T) {
	notFound := []*tfprotov6.Diagnostic{{
		Severity: tfprotov6.DiagnosticSeverityError,
		Summary:  "Client Error",
		Detail:   "DNS zone example.com not found",
	}}
	if !dnsZoneNotFound(notFound) {
		t.Error("the not-found diagnostic is not recognized")
	}
	other := []*tfprotov6.Diagnostic{{
		Severity: tfprotov6.DiagnosticSeverityError,
		Summary:  "Client Error",
		Detail:   "Error reading freeipa DNS zone: connection refused",
	}}
	if dnsZoneNotFound(other) {
		t.Error("an unrelated error is treated as not found")
	}
}
