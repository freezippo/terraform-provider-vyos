# vyos_snmp

<!-- cmd/gen makes this file. Do not change it. -->

Simple Network Management Protocol (SNMP).

VyOS path: `service snmp`

## Import

```bash
tofu import vyos_snmp.example 'service snmp'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `communities` | map of objects | Community name. Key rule: Community string is limited to alphanumerical characters, -, _, !, @, \*, and # with a total lenght of 100. See the section below. |
| `contact` | string | Contact information. Rule: Contact information is limited to 255 characters or less. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `listen_addresses` | map of objects | IP address to listen for incoming SNMP requests. Key rule: the VyOS format ip-address. See the section below. |
| `location` | string | Location information. Rule: Location is limited to 255 characters or less. |
| `mib_interface_max` | number | Sets the maximum number of interfaces included in IF-MIB data collection. Rule: the range 1 to 4294967295. |
| `mib_interfaces` | set of string | Sets the interface name prefix to include in the IF-MIB data collection. Rule: the pattern ^(?:(br\|bond\|dum\|eth\|gnv\|macsec\|peth\|sstpc\|tun\|veth\|vti\|vtun\|vxlan\|wg\|wlan\|wwan))$. |
| `oid_enable` | set of string | Enable specific OIDs that by default are disable. Rule: OID must be one of the liste options. |
| `protocol` | string | Protocol to be used (TCP/UDP). Rule: the pattern ^(?:(udp\|tcp))$. VyOS default: `udp`. |
| `script_extensions` | map of objects | Extension name. Key rule: Script extension contains invalid characters. See the section below. |
| `smux_peers` | set of string | Register a subtree for SMUX-based processing. |
| `trap_source` | string | SNMP trap source address. Rule: the VyOS format ip-address. |
| `trap_targets` | map of objects | Address of trap target. Key rule: the VyOS format ip-address. See the section below. |
| `v3_engineid` | string | Specifies the EngineID that uniquely identify an agent (e.g. 000000000000000000000002). Rule: ID must contain an even number (from 2 to 36) of hex digits. |
| `v3_groups` | map of objects | Specifies the group with name groupname. See the section below. |
| `v3_trap_targets` | map of objects | Defines SNMP target for inform or traps for IP. Key rule: the VyOS format ipv4-address or the VyOS format ipv6-address. See the section below. |
| `v3_users` | map of objects | Specifies the user with name username. Key rule: Illegal characters in name. See the section below. |
| `v3_views` | map of objects | Specifies the view with name viewname. Key rule: Illegal characters in name. See the section below. |
| `vrf` | string | VRF instance name. Rule: VRF instance name must be 15 characters or less and can not be named as regular network interfaces. A name must starts from a letter. |

### `communities.<key>`

| Attribute | Type | Description |
|---|---|---|
| `authorization` | string | Authorization type. Rule: Authorization type must be either 'rw' or 'ro'. VyOS default: `ro`. |
| `clients` | set of string | IP address of SNMP client allowed to contact system. Rule: the VyOS format ipv4-address or the VyOS format ipv6-address. |
| `networks` | set of string | Subnet of SNMP client(s) allowed to contact system. Rule: the VyOS format ip-prefix. VyOS default: `0.0.0.0/0 ::/0`. |

### `listen_addresses.<key>`

| Attribute | Type | Description |
|---|---|---|
| `port` | number | Port number used by connection. Rule: Port number must be in range 1 to 65535. VyOS default: `161`. |

### `script_extensions.<key>`

| Attribute | Type | Description |
|---|---|---|
| `script` | string | Script location and name. Rule: Script extension contains invalid characters. |

### `trap_targets.<key>`

| Attribute | Type | Description |
|---|---|---|
| `community` | string, required, sensitive | Community used when sending trap information. |
| `port` | number | Port number used by connection. Rule: Port number must be in range 1 to 65535. VyOS default: `162`. |

### `v3_groups.<key>`

| Attribute | Type | Description |
|---|---|---|
| `mode` | string | Define access permission. Rule: Authorization type must be either 'rw' or 'ro'. VyOS default: `ro`. |
| `seclevel` | string | Security levels. Rule: the pattern ^(?:(noauth\|auth\|priv))$. VyOS default: `auth`. |
| `view` | string | Defines the name of view. |

### `v3_trap_targets.<key>`

| Attribute | Type | Description |
|---|---|---|
| `auth_encrypted_password` | string, sensitive | Defines the encrypted key for authentication. Rule: Encrypted key must only contain hex digits. |
| `auth_type` | string | Define used protocol. Rule: the pattern ^(?:(md5\|sha))$. VyOS default: `md5`. |
| `port` | number | Port number used by connection. Rule: Port number must be in range 1 to 65535. VyOS default: `162`. |
| `privacy_encrypted_password` | string, sensitive | Defines the encrypted key for privacy protocol. Rule: Encrypted key must only contain hex digits. |
| `privacy_type` | string | Defines the protocol for privacy. Rule: the pattern ^(?:(des\|aes))$. VyOS default: `des`. |
| `protocol` | string | Protocol to be used (TCP/UDP). Rule: the pattern ^(?:(udp\|tcp))$. VyOS default: `udp`. |
| `type` | string | Specifies the type of notification between inform and trap. Rule: the pattern ^(?:(inform\|trap))$. VyOS default: `inform`. |
| `user` | string | Defines username for authentication. |

### `v3_users.<key>`

| Attribute | Type | Description |
|---|---|---|
| `auth_encrypted_password` | string, sensitive | Defines the encrypted key for authentication. Rule: Encrypted key must only contain hex digits. |
| `auth_type` | string | Define used protocol. Rule: the pattern ^(?:(md5\|sha))$. VyOS default: `md5`. |
| `group` | string | Specifies group for user name. |
| `mode` | string | Define access permission. Rule: Authorization type must be either 'rw' or 'ro'. VyOS default: `ro`. |
| `privacy_encrypted_password` | string, sensitive | Defines the encrypted key for privacy protocol. Rule: Encrypted key must only contain hex digits. |
| `privacy_type` | string | Defines the protocol for privacy. Rule: the pattern ^(?:(des\|aes))$. VyOS default: `des`. |

### `v3_views.<key>`

| Attribute | Type | Description |
|---|---|---|
| `oids` | map of objects | Specifies the oid. Key rule: OID must start from a number. See the section below. |

### `v3_views.<key>.oids.<key>`

| Attribute | Type | Description |
|---|---|---|
| `exclude` | set of string | Exclude is an optional argument. |
| `mask` | string | Defines a bit-mask that is indicating which subidentifiers of the associated subtree OID should be regarded as significant. Rule: MASK is a list of hex octets, separated by '.' or ':'. |
