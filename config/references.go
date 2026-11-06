package config

import "github.com/crossplane/upjet/v2/pkg/config"

// Terraform resources that other resources refer to by name.
const (
	tfUser         = "freeipa_user"
	tfGroup        = "freeipa_group"
	tfHost         = "freeipa_host"
	tfHostGroup    = "freeipa_hostgroup"
	tfHBACPolicy   = "freeipa_hbac_policy"
	tfSudoCmd      = "freeipa_sudo_cmd"
	tfSudoCmdGroup = "freeipa_sudo_cmdgroup"
	tfSudoRule     = "freeipa_sudo_rule"
	tfAutomember   = "freeipa_automemberadd"
	tfDNSZone      = "freeipa_dns_zone"
)

// referenceMap lists, per resource and argument, the resource whose external
// name (the FreeIPA object name) the argument holds. Upjet generates a *Ref
// and a *Selector field (or *Refs and *Selector for lists) for each of them.
var referenceMap = map[string]map[string]string{
	"freeipa_user_group_membership": {
		"name":   tfGroup,
		"user":   tfUser,
		"users":  tfUser,
		"group":  tfGroup,
		"groups": tfGroup,
	},
	"freeipa_host_hostgroup_membership": {
		"name":       tfHostGroup,
		"host":       tfHost,
		"hosts":      tfHost,
		"hostgroup":  tfHostGroup,
		"hostgroups": tfHostGroup,
	},
	"freeipa_dns_record": {
		"zone_name": tfDNSZone,
	},
	"freeipa_hbac_policy_host_membership": {
		"name":       tfHBACPolicy,
		"host":       tfHost,
		"hosts":      tfHost,
		"hostgroup":  tfHostGroup,
		"hostgroups": tfHostGroup,
	},
	"freeipa_hbac_policy_service_membership": {
		"name": tfHBACPolicy,
	},
	"freeipa_hbac_policy_user_membership": {
		"name":   tfHBACPolicy,
		"user":   tfUser,
		"users":  tfUser,
		"group":  tfGroup,
		"groups": tfGroup,
	},
	"freeipa_sudo_cmdgroup_membership": {
		"name":     tfSudoCmdGroup,
		"sudocmd":  tfSudoCmd,
		"sudocmds": tfSudoCmd,
	},
	"freeipa_sudo_rule_option": {
		"name": tfSudoRule,
	},
	"freeipa_sudo_rule_allowcmd_membership": {
		"name":           tfSudoRule,
		"sudocmd":        tfSudoCmd,
		"sudocmds":       tfSudoCmd,
		"sudocmd_group":  tfSudoCmdGroup,
		"sudocmd_groups": tfSudoCmdGroup,
	},
	"freeipa_sudo_rule_denycmd_membership": {
		"name":           tfSudoRule,
		"sudocmd":        tfSudoCmd,
		"sudocmds":       tfSudoCmd,
		"sudocmd_group":  tfSudoCmdGroup,
		"sudocmd_groups": tfSudoCmdGroup,
	},
	"freeipa_sudo_rule_host_membership": {
		"name":       tfSudoRule,
		"host":       tfHost,
		"hosts":      tfHost,
		"hostgroup":  tfHostGroup,
		"hostgroups": tfHostGroup,
	},
	"freeipa_sudo_rule_user_membership": {
		"name":   tfSudoRule,
		"user":   tfUser,
		"users":  tfUser,
		"group":  tfGroup,
		"groups": tfGroup,
	},
	"freeipa_sudo_rule_runasuser_membership": {
		"name":       tfSudoRule,
		"runasuser":  tfUser,
		"runasusers": tfUser,
	},
	"freeipa_sudo_rule_runasgroup_membership": {
		"name":        tfSudoRule,
		"runasgroup":  tfGroup,
		"runasgroups": tfGroup,
	},
	"freeipa_automemberadd_condition": {
		"name": tfAutomember,
	},
}

// References wires the name arguments of every resource to the resources they
// identify.
func References() config.ResourceOption {
	return func(r *config.Resource) {
		for arg, target := range referenceMap[r.Name] {
			if _, ok := r.TerraformResource.Schema[arg]; !ok {
				continue
			}
			r.References[arg] = config.Reference{TerraformName: target}
		}
	}
}
