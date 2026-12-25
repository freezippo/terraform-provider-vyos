---
page_title: "vyos_snmp Resource"
subcategory: "Services"
description: |-
  Configures the SNMP agent for the monitoring of the router.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_snmp

Configures the SNMP agent for the monitoring of the router.

VyOS path: `service snmp`

> **Warning:** The names in `communities` are secrets, but they are map keys. OpenTofu shows them in the plan. For a secret access, use SNMPv3.

## Example Usage

```hcl
resource "vyos_snmp" "main" {
  location         = "Rack 1"
  contact          = "noc@example.com"
  listen_addresses = { "10.0.0.1" = {} }

  # SNMPv3 with encrypted passwords. They are valid only for this engine ID.
  # Use a different engine ID on each router.
  v3_engineid = "000000000000000000000002"

  v3_views  = { all = { oids = { "1" = {} } } }
  v3_groups = { monitoring = { mode = "ro", seclevel = "priv", view = "all" } }
  v3_users = {
    prometheus = {
      group                      = "monitoring"
      auth_type                  = "sha"
      auth_encrypted_password    = var.snmp_auth_key
      privacy_type               = "aes"
      privacy_encrypted_password = var.snmp_privacy_key
    }
  }
}
```

Declare `var.snmp_auth_key` and `var.snmp_privacy_key` as an input variable with `sensitive = true`. Do not write secrets in the configuration.

## Dependencies

VyOS needs these items first. Refer to them, or write `depends_on`:

- An interface with the listen address

## Notes

- A router has only one resource of this type.
- The resource accepts only encrypted SNMPv3 passwords, because VyOS changes a plain password during the commit. To get the value, set the plain password on a router one time, commit, and read the encrypted password with `show service snmp v3`.
- Always set `v3_engineid` together with `v3_users`. New VyOS versions reject users without it. The encrypted passwords depend on the engine ID: set the same engine ID on the router before you set the plain password, and make new encrypted passwords if you change it.
- The encrypted value depends on the engine ID of the router. It is not correct for a router with a different engine ID.

## Schema

### Optional

- `communities` (Map of Object) Community name. Map key: Community string is limited to alphanumerical characters, -, \_, !, @, \*, and # with a total lenght of 100. See the [nested schema](#nested--communities).
- `contact` (String) Contact information. Value: a text with a maximum of 255 characters.
- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `listen_addresses` (Map of Object) IP address to listen for incoming SNMP requests. Map key: an IP address. See the [nested schema](#nested--listen_addresses).
- `location` (String) Location information. Value: a text with a maximum of 255 characters.
- `mib_interface_max` (Number) Sets the maximum number of interfaces included in IF-MIB data collection. Value: 1 to 4294967295.
- `mib_interfaces` (Set of String) Sets the interface name prefix to include in the IF-MIB data collection. Values: `br`, `bond`, `dum`, `eth`, `gnv`, `macsec`, `peth`, `sstpc`, `tun`, `veth`, `vti`, `vtun`, `vxlan`, `wg`, `wlan` or `wwan`.
- `oid_enable` (Set of String) Enable specific OIDs that by default are disable. Values: `ip-forward`, `ip-route-table`, `ip-net-to-media-table` or `ip-net-to-physical-phys-address`.
- `protocol` (String) Protocol to be used (TCP/UDP). Values: `udp` or `tcp`. VyOS default: `udp`.
- `script_extensions` (Map of Object) Extension name. Map key: Script extension contains invalid characters. See the [nested schema](#nested--script_extensions).
- `smux_peers` (Set of String) Register a subtree for SMUX-based processing.
- `trap_source` (String) SNMP trap source address. Value: an IP address.
- `trap_targets` (Map of Object) Address of trap target. Map key: an IP address. See the [nested schema](#nested--trap_targets).
- `v3_engineid` (String) Specifies the EngineID that uniquely identify an agent (e.g. 000000000000000000000002). Rule: ID must contain an even number (from 2 to 36) of hex digits.
- `v3_groups` (Map of Object) Specifies the group with name groupname. See the [nested schema](#nested--v3_groups).
- `v3_trap_targets` (Map of Object) Defines SNMP target for inform or traps for IP. Map key: an IPv4 address or an IPv6 address. See the [nested schema](#nested--v3_trap_targets).
- `v3_users` (Map of Object) Specifies the user with name username. Map key: Illegal characters in name. See the [nested schema](#nested--v3_users).
- `v3_views` (Map of Object) Specifies the view with name viewname. Map key: Illegal characters in name. See the [nested schema](#nested--v3_views).
- `vrf` (String) VRF instance name. Value: a VRF name.

<a id="nested--communities"></a>
### Nested schema for `communities.<key>`

Optional:

- `authorization` (String) Authorization type. Values: `ro` or `rw`. VyOS default: `ro`.
- `clients` (Set of String) IP address of SNMP client allowed to contact system. Values: an IPv4 address or an IPv6 address.
- `networks` (Set of String) Subnet of SNMP client(s) allowed to contact system. Value: a network, for example `192.0.2.0/24`. VyOS default: `0.0.0.0/0 ::/0`.

<a id="nested--listen_addresses"></a>
### Nested schema for `listen_addresses.<key>`

Optional:

- `port` (Number) Port number used by connection. Value: 1 to 65535. VyOS default: `161`.

<a id="nested--script_extensions"></a>
### Nested schema for `script_extensions.<key>`

Optional:

- `script` (String) Script location and name. Rule: Script extension contains invalid characters.

<a id="nested--trap_targets"></a>
### Nested schema for `trap_targets.<key>`

Required:

- `community` (String, Sensitive) Community used when sending trap information.

Optional:

- `port` (Number) Port number used by connection. Value: 1 to 65535. VyOS default: `162`.

<a id="nested--v3_groups"></a>
### Nested schema for `v3_groups.<key>`

Optional:

- `mode` (String) Define access permission. Values: `ro` or `rw`. VyOS default: `ro`.
- `seclevel` (String) Security levels. Values: `noauth`, `auth` or `priv`. VyOS default: `auth`.
- `view` (String) Defines the name of view.

<a id="nested--v3_trap_targets"></a>
### Nested schema for `v3_trap_targets.<key>`

Optional:

- `auth_encrypted_password` (String, Sensitive) Defines the encrypted key for authentication. Value: hexadecimal digits.
- `auth_type` (String) Define used protocol. Values: `md5` or `sha`. VyOS default: `md5`.
- `port` (Number) Port number used by connection. Value: 1 to 65535. VyOS default: `162`.
- `privacy_encrypted_password` (String, Sensitive) Defines the encrypted key for privacy protocol. Value: hexadecimal digits.
- `privacy_type` (String) Defines the protocol for privacy. Values: `des` or `aes`. VyOS default: `des`.
- `protocol` (String) Protocol to be used (TCP/UDP). Values: `udp` or `tcp`. VyOS default: `udp`.
- `type` (String) Specifies the type of notification between inform and trap. Values: `inform` or `trap`. VyOS default: `inform`.
- `user` (String) Defines username for authentication.

<a id="nested--v3_users"></a>
### Nested schema for `v3_users.<key>`

Optional:

- `auth_encrypted_password` (String, Sensitive) Defines the encrypted key for authentication. Value: hexadecimal digits.
- `auth_type` (String) Define used protocol. Values: `md5` or `sha`. VyOS default: `md5`.
- `group` (String) Specifies group for user name.
- `mode` (String) Define access permission. Values: `ro` or `rw`. VyOS default: `ro`.
- `privacy_encrypted_password` (String, Sensitive) Defines the encrypted key for privacy protocol. Value: hexadecimal digits.
- `privacy_type` (String) Defines the protocol for privacy. Values: `des` or `aes`. VyOS default: `des`.

<a id="nested--v3_views"></a>
### Nested schema for `v3_views.<key>`

Optional:

- `oids` (Map of Object) Specifies the oid. Map key: OID must start from a number. See the [nested schema](#nested--v3_views--oids).

<a id="nested--v3_views--oids"></a>
### Nested schema for `v3_views.<key>.oids.<key>`

Optional:

- `exclude` (Set of String) Exclude is an optional argument.
- `mask` (String) Defines a bit-mask that is indicating which subidentifiers of the associated subtree OID should be regarded as significant. Rule: MASK is a list of hex octets, separated by '.' or ':'.

## Import

The ID is always `service snmp`.

```bash
tofu import vyos_snmp.main 'service snmp'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_snmp.main
  id = "service snmp"
}
```
