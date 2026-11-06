package config

import "github.com/crossplane/upjet/v2/pkg/config"

// groupKind is the API group (below the root group) and the kind of a
// resource.
type groupKind struct {
	group string
	kind  string
}

// groupKindMap places the resources into API groups by FreeIPA area, below
// freeipa.crossplane.io (cluster-scoped) and freeipa.m.crossplane.io
// (namespaced), with descriptive kinds instead of upjet's default
// word-splitting, which would produce groups like "sudo" with kind
// "RuleRunasgroupMembership" or "automemberadd" with kind "Condition".
var groupKindMap = map[string]groupKind{
	"freeipa_user":                  {"identity", "User"},
	"freeipa_group":                 {"identity", "Group"},
	"freeipa_user_group_membership": {"identity", "GroupMembership"},
	"freeipa_sysaccount":            {"identity", "SystemAccount"},

	"freeipa_host":                      {"host", "Host"},
	"freeipa_hostgroup":                 {"host", "HostGroup"},
	"freeipa_host_hostgroup_membership": {"host", "HostGroupMembership"},

	"freeipa_dns_zone":          {"dns", "Zone"},
	"freeipa_dns_forward_zone":  {"dns", "ForwardZone"},
	"freeipa_dns_record":        {"dns", "Record"},
	"freeipa_dns_server":        {"dns", "Server"},
	"freeipa_dns_global_config": {"dns", "GlobalConfig"},

	"freeipa_hbac_policy":                    {"hbac", "Policy"},
	"freeipa_hbac_policy_host_membership":    {"hbac", "PolicyHostMembership"},
	"freeipa_hbac_policy_service_membership": {"hbac", "PolicyServiceMembership"},
	"freeipa_hbac_policy_user_membership":    {"hbac", "PolicyUserMembership"},

	"freeipa_sudo_cmd":                        {"sudo", "Command"},
	"freeipa_sudo_cmdgroup":                   {"sudo", "CommandGroup"},
	"freeipa_sudo_cmdgroup_membership":        {"sudo", "CommandGroupMembership"},
	"freeipa_sudo_rule":                       {"sudo", "Rule"},
	"freeipa_sudo_rule_option":                {"sudo", "RuleOption"},
	"freeipa_sudo_rule_allowcmd_membership":   {"sudo", "RuleAllowCommandMembership"},
	"freeipa_sudo_rule_denycmd_membership":    {"sudo", "RuleDenyCommandMembership"},
	"freeipa_sudo_rule_host_membership":       {"sudo", "RuleHostMembership"},
	"freeipa_sudo_rule_user_membership":       {"sudo", "RuleUserMembership"},
	"freeipa_sudo_rule_runasuser_membership":  {"sudo", "RuleRunAsUserMembership"},
	"freeipa_sudo_rule_runasgroup_membership": {"sudo", "RuleRunAsGroupMembership"},

	"freeipa_automemberadd":           {"automember", "Rule"},
	"freeipa_automemberadd_condition": {"automember", "Condition"},
}

// GroupKindOverrides sets the API group and kind of every resource.
func GroupKindOverrides() config.ResourceOption {
	return func(r *config.Resource) {
		if gk, ok := groupKindMap[r.Name]; ok {
			r.ShortGroup = gk.group
			r.Kind = gk.kind
		}
	}
}
