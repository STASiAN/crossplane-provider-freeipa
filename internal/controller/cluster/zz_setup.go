// SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package controller

import (
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/crossplane/upjet/v2/pkg/controller"

	condition "github.com/STASiAN/crossplane-provider-freeipa/internal/controller/cluster/automember/condition"
	rule "github.com/STASiAN/crossplane-provider-freeipa/internal/controller/cluster/automember/rule"
	forwardzone "github.com/STASiAN/crossplane-provider-freeipa/internal/controller/cluster/dns/forwardzone"
	globalconfig "github.com/STASiAN/crossplane-provider-freeipa/internal/controller/cluster/dns/globalconfig"
	record "github.com/STASiAN/crossplane-provider-freeipa/internal/controller/cluster/dns/record"
	server "github.com/STASiAN/crossplane-provider-freeipa/internal/controller/cluster/dns/server"
	zone "github.com/STASiAN/crossplane-provider-freeipa/internal/controller/cluster/dns/zone"
	policy "github.com/STASiAN/crossplane-provider-freeipa/internal/controller/cluster/hbac/policy"
	policyhostmembership "github.com/STASiAN/crossplane-provider-freeipa/internal/controller/cluster/hbac/policyhostmembership"
	policyservicemembership "github.com/STASiAN/crossplane-provider-freeipa/internal/controller/cluster/hbac/policyservicemembership"
	policyusermembership "github.com/STASiAN/crossplane-provider-freeipa/internal/controller/cluster/hbac/policyusermembership"
	host "github.com/STASiAN/crossplane-provider-freeipa/internal/controller/cluster/host/host"
	hostgroup "github.com/STASiAN/crossplane-provider-freeipa/internal/controller/cluster/host/hostgroup"
	hostgroupmembership "github.com/STASiAN/crossplane-provider-freeipa/internal/controller/cluster/host/hostgroupmembership"
	group "github.com/STASiAN/crossplane-provider-freeipa/internal/controller/cluster/identity/group"
	groupmembership "github.com/STASiAN/crossplane-provider-freeipa/internal/controller/cluster/identity/groupmembership"
	systemaccount "github.com/STASiAN/crossplane-provider-freeipa/internal/controller/cluster/identity/systemaccount"
	user "github.com/STASiAN/crossplane-provider-freeipa/internal/controller/cluster/identity/user"
	providerconfig "github.com/STASiAN/crossplane-provider-freeipa/internal/controller/cluster/providerconfig"
	command "github.com/STASiAN/crossplane-provider-freeipa/internal/controller/cluster/sudo/command"
	commandgroup "github.com/STASiAN/crossplane-provider-freeipa/internal/controller/cluster/sudo/commandgroup"
	commandgroupmembership "github.com/STASiAN/crossplane-provider-freeipa/internal/controller/cluster/sudo/commandgroupmembership"
	rulesudo "github.com/STASiAN/crossplane-provider-freeipa/internal/controller/cluster/sudo/rule"
	ruleallowcommandmembership "github.com/STASiAN/crossplane-provider-freeipa/internal/controller/cluster/sudo/ruleallowcommandmembership"
	ruledenycommandmembership "github.com/STASiAN/crossplane-provider-freeipa/internal/controller/cluster/sudo/ruledenycommandmembership"
	rulehostmembership "github.com/STASiAN/crossplane-provider-freeipa/internal/controller/cluster/sudo/rulehostmembership"
	ruleoption "github.com/STASiAN/crossplane-provider-freeipa/internal/controller/cluster/sudo/ruleoption"
	rulerunasgroupmembership "github.com/STASiAN/crossplane-provider-freeipa/internal/controller/cluster/sudo/rulerunasgroupmembership"
	rulerunasusermembership "github.com/STASiAN/crossplane-provider-freeipa/internal/controller/cluster/sudo/rulerunasusermembership"
	ruleusermembership "github.com/STASiAN/crossplane-provider-freeipa/internal/controller/cluster/sudo/ruleusermembership"
)

// Setup creates all controllers with the supplied logger and adds them to
// the supplied manager.
func Setup(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		condition.Setup,
		rule.Setup,
		forwardzone.Setup,
		globalconfig.Setup,
		record.Setup,
		server.Setup,
		zone.Setup,
		policy.Setup,
		policyhostmembership.Setup,
		policyservicemembership.Setup,
		policyusermembership.Setup,
		host.Setup,
		hostgroup.Setup,
		hostgroupmembership.Setup,
		group.Setup,
		groupmembership.Setup,
		systemaccount.Setup,
		user.Setup,
		providerconfig.Setup,
		command.Setup,
		commandgroup.Setup,
		commandgroupmembership.Setup,
		rulesudo.Setup,
		ruleallowcommandmembership.Setup,
		ruledenycommandmembership.Setup,
		rulehostmembership.Setup,
		ruleoption.Setup,
		rulerunasgroupmembership.Setup,
		rulerunasusermembership.Setup,
		ruleusermembership.Setup,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupGated creates all controllers with the supplied logger and adds them to
// the supplied manager gated.
func SetupGated(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		condition.SetupGated,
		rule.SetupGated,
		forwardzone.SetupGated,
		globalconfig.SetupGated,
		record.SetupGated,
		server.SetupGated,
		zone.SetupGated,
		policy.SetupGated,
		policyhostmembership.SetupGated,
		policyservicemembership.SetupGated,
		policyusermembership.SetupGated,
		host.SetupGated,
		hostgroup.SetupGated,
		hostgroupmembership.SetupGated,
		group.SetupGated,
		groupmembership.SetupGated,
		systemaccount.SetupGated,
		user.SetupGated,
		providerconfig.SetupGated,
		command.SetupGated,
		commandgroup.SetupGated,
		commandgroupmembership.SetupGated,
		rulesudo.SetupGated,
		ruleallowcommandmembership.SetupGated,
		ruledenycommandmembership.SetupGated,
		rulehostmembership.SetupGated,
		ruleoption.SetupGated,
		rulerunasgroupmembership.SetupGated,
		rulerunasusermembership.SetupGated,
		ruleusermembership.SetupGated,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupWebhookWithManager registers conversion webhooks for all resource kinds in the group.
func SetupWebhookWithManager(mgr ctrl.Manager) error {
	for _, setup := range []func(ctrl.Manager) error{
		condition.SetupWebhookWithManager,
		rule.SetupWebhookWithManager,
		forwardzone.SetupWebhookWithManager,
		globalconfig.SetupWebhookWithManager,
		record.SetupWebhookWithManager,
		server.SetupWebhookWithManager,
		zone.SetupWebhookWithManager,
		policy.SetupWebhookWithManager,
		policyhostmembership.SetupWebhookWithManager,
		policyservicemembership.SetupWebhookWithManager,
		policyusermembership.SetupWebhookWithManager,
		host.SetupWebhookWithManager,
		hostgroup.SetupWebhookWithManager,
		hostgroupmembership.SetupWebhookWithManager,
		group.SetupWebhookWithManager,
		groupmembership.SetupWebhookWithManager,
		systemaccount.SetupWebhookWithManager,
		user.SetupWebhookWithManager,
		providerconfig.SetupWebhookWithManager,
		command.SetupWebhookWithManager,
		commandgroup.SetupWebhookWithManager,
		commandgroupmembership.SetupWebhookWithManager,
		rulesudo.SetupWebhookWithManager,
		ruleallowcommandmembership.SetupWebhookWithManager,
		ruledenycommandmembership.SetupWebhookWithManager,
		rulehostmembership.SetupWebhookWithManager,
		ruleoption.SetupWebhookWithManager,
		rulerunasgroupmembership.SetupWebhookWithManager,
		rulerunasusermembership.SetupWebhookWithManager,
		ruleusermembership.SetupWebhookWithManager,
	} {
		if err := setup(mgr); err != nil {
			return err
		}
	}
	return nil
}
