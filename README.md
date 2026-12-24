# crossplane-provider-freeipa

`crossplane-provider-freeipa` is a [Crossplane](https://crossplane.io/) provider
for [FreeIPA](https://www.freeipa.org/) and Red Hat Identity Management. It is
built with [Upjet](https://github.com/crossplane/upjet) code generation from the
[rework-space-com/freeipa](https://registry.terraform.io/providers/rework-space-com/freeipa/latest)
Terraform provider (v5.6.0) and exposes XRM-conformant managed resources for the
FreeIPA API.

## Installation

Install the provider with Crossplane v2.x:

```yaml
apiVersion: pkg.crossplane.io/v1
kind: Provider
metadata:
  name: crossplane-provider-freeipa
spec:
  package: ghcr.io/stasian/crossplane-provider-freeipa:v0.1.0
```

## Configuration

Create a credentials secret and a `ProviderConfig`. The credentials JSON keys
mirror the Terraform provider attributes: `host`, `username` and `password` are
required, `insecure` and `ca_certificate` are optional. The `FREEIPA_*`
environment variables of the Terraform provider are not used.

`host` is a hostname or an IP address with an optional port (`ipa.example.com`,
`192.0.2.1:8443`, `[2001:db8::1]`), not a URL.

`ca_certificate` holds the PEM content of the CA bundle (at most 1 MiB), not a
path; it is written to a file in the pod's temporary directory, because the
Terraform provider only reads the CA from a file. Without `ca_certificate` and
with `insecure: false` the system trust store is used.

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: freeipa-creds
  namespace: crossplane-system
type: Opaque
stringData:
  credentials: |
    {
      "host": "ipa.example.com",
      "username": "admin",
      "password": "<password>",
      "ca_certificate": "-----BEGIN CERTIFICATE-----\n...\n-----END CERTIFICATE-----\n"
    }
---
apiVersion: freeipa.crossplane.io/v1beta1
kind: ProviderConfig
metadata:
  name: default
spec:
  credentials:
    source: Secret
    secretRef:
      name: freeipa-creds
      namespace: crossplane-system
      key: credentials
```

Then create managed resources, e.g.:

```yaml
apiVersion: identity.freeipa.crossplane.io/v1alpha1
kind: User
metadata:
  name: jdoe
spec:
  forProvider:
    name: jdoe
    firstName: John
    lastName: Doe
  providerConfigRef:
    name: default
```

Membership resources refer to the objects they connect, by name or through
`*Ref`/`*Selector` fields:

```yaml
apiVersion: identity.freeipa.m.crossplane.io/v1alpha1
kind: GroupMembership
metadata:
  name: developers-members
  namespace: crossplane-system
spec:
  forProvider:
    identifier: crossplane
    nameRef:
      name: developers
    usersRefs:
      - name: jdoe
  providerConfigRef:
    name: default
    kind: ProviderConfig
```

See [`examples/`](examples/) for more.

## Resource coverage

Every `freeipa_*` resource of the Terraform provider is generated. The kinds
are grouped by FreeIPA area into `<area>.freeipa.crossplane.io` (cluster-scoped,
legacy) and `<area>.freeipa.m.crossplane.io` (namespaced, Crossplane v2 style):

| Group | Kind | Terraform resource |
| --- | --- | --- |
| `identity` | `User` | `freeipa_user` |
| `identity` | `Group` | `freeipa_group` |
| `identity` | `GroupMembership` | `freeipa_user_group_membership` |
| `identity` | `SystemAccount` | `freeipa_sysaccount` |
| `host` | `Host` | `freeipa_host` |
| `host` | `HostGroup` | `freeipa_hostgroup` |
| `host` | `HostGroupMembership` | `freeipa_host_hostgroup_membership` |
| `dns` | `Zone` | `freeipa_dns_zone` |
| `dns` | `ForwardZone` | `freeipa_dns_forward_zone` |
| `dns` | `Record` | `freeipa_dns_record` |
| `dns` | `Server` | `freeipa_dns_server` |
| `dns` | `GlobalConfig` | `freeipa_dns_global_config` |
| `hbac` | `Policy` | `freeipa_hbac_policy` |
| `hbac` | `PolicyHostMembership` | `freeipa_hbac_policy_host_membership` |
| `hbac` | `PolicyServiceMembership` | `freeipa_hbac_policy_service_membership` |
| `hbac` | `PolicyUserMembership` | `freeipa_hbac_policy_user_membership` |
| `sudo` | `Command` | `freeipa_sudo_cmd` |
| `sudo` | `CommandGroup` | `freeipa_sudo_cmdgroup` |
| `sudo` | `CommandGroupMembership` | `freeipa_sudo_cmdgroup_membership` |
| `sudo` | `Rule` | `freeipa_sudo_rule` |
| `sudo` | `RuleOption` | `freeipa_sudo_rule_option` |
| `sudo` | `RuleAllowCommandMembership` | `freeipa_sudo_rule_allowcmd_membership` |
| `sudo` | `RuleDenyCommandMembership` | `freeipa_sudo_rule_denycmd_membership` |
| `sudo` | `RuleHostMembership` | `freeipa_sudo_rule_host_membership` |
| `sudo` | `RuleUserMembership` | `freeipa_sudo_rule_user_membership` |
| `sudo` | `RuleRunAsUserMembership` | `freeipa_sudo_rule_runasuser_membership` |
| `sudo` | `RuleRunAsGroupMembership` | `freeipa_sudo_rule_runasgroup_membership` |
| `automember` | `Rule` | `freeipa_automemberadd` |
| `automember` | `Condition` | `freeipa_automemberadd_condition` |

### External names

FreeIPA identifies objects by name, so `spec.forProvider` carries the FreeIPA
name (`name`, `zoneName`, `serverName`) and the external name is the Terraform
ID: the object name for most kinds, `<name>/<type>/<member or identifier>` for
memberships, the absolute zone name (`example.com.`) for DNS zones and
`<zone>_<name>_<type>` for DNS records. Until the external name is known, it is
derived from the parameters, so an object that already exists in FreeIPA is
adopted instead of failing to be created.

The automember kinds are the exception: the Terraform provider cannot tell a
missing automember rule from an existing one on read, so they are always
created and an existing rule of the same name makes the creation fail.

### References

Membership kinds resolve their `name` (the group, host group, HBAC policy, sudo
rule or command group) and their members (`user(s)`, `group(s)`, `host(s)`,
`hostgroup(s)`, `sudocmd(s)`, `sudocmdGroup(s)`, `runasuser(s)`,
`runasgroup(s)`) from the corresponding kinds. `RuleOption` refers to its sudo
rule, `automember` `Condition` to its `Rule`, and `dns` `Record` to its `Zone`.
HBAC services have no Terraform resource and are set by name.

## Security

- Whoever may create managed resources acts with the rights of the account in
  the `ProviderConfig` they refer to. A resource named after an existing
  FreeIPA object silently takes it under management (see
  [External names](#external-names)), and deleting the managed resource deletes
  the object. Grant access to the managed resource kinds accordingly, and set
  `managementPolicies` without `Delete` on resources that must outlive them.
- Use a dedicated FreeIPA account with a role limited to the objects the
  provider manages, not `admin`.
- Passwords generated by FreeIPA (`randomPassword: true` on a `Host` or a
  `SystemAccount`) are not kept in the resource status; they are only
  published as `attribute.generated_password` (`Host`) and
  `attribute.random_password` (`SystemAccount`) of the connection secret, so
  set `writeConnectionSecretToRef` to get them.
- The FreeIPA client has no request timeouts, and `host` may name any address
  the pod can reach. Restrict the egress of the provider pod to the FreeIPA
  servers with a `NetworkPolicy`.

## Development

```bash
make submodules   # initialize the build submodule
make generate     # regenerate APIs/controllers from the Terraform schema
make build        # build binaries and packages
make run          # run the controller out-of-cluster against $KUBECONFIG
```

The Terraform provider runs embedded in the controller (upjet no-fork mode
through the Terraform Plugin Framework), so no Terraform CLI is involved at
runtime.

## Releasing

Push a `v*` tag; the [`publish`](.github/workflows/publish.yml) workflow builds
the multi-arch package and pushes it to
`ghcr.io/stasian/crossplane-provider-freeipa`.

## Report a Bug

For filing bugs, suggesting improvements, or requesting new features, please
open an [issue](https://github.com/STASiAN/crossplane-provider-freeipa/issues).

## Licensing

crossplane-provider-freeipa is under the Apache 2.0 license.
