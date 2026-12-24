# vyos_nat_destination_rule

<!-- cmd/gen makes this file. Do not change it. -->

Rule number for NAT.

VyOS path: `nat destination rule {rule}`

## Import

```bash
tofu import vyos_nat_destination_rule.example '<rule>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `rule` | string, required | Rule number for NAT. A change replaces the resource. Rule: NAT rule number must be between 1 and 999999. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `destination_address` | string | IP address, subnet, or range. |
| `destination_fqdn` | string | Fully qualified domain name. Rule: the VyOS format fqdn. |
| `destination_group_address_group` | string | Group of addresses. |
| `destination_group_domain_group` | string | Group of domains. |
| `destination_group_mac_group` | string | Group of MAC addresses. |
| `destination_group_network_group` | string | Group of networks. |
| `destination_group_port_group` | string | Group of ports. |
| `destination_port` | string | Port number. |
| `disable` | bool | Disable instance. |
| `exclude` | bool | Exclude packets matching this rule from NAT. |
| `inbound_interface_group` | string | Match interface-group. |
| `inbound_interface_name` | string | Match interface. Rule: the pattern ^(?:(\!?)(bond\|br\|dum\|en\|ersp\|eth\|gnv\|ifb\|ipoe\|lan\|l2tp\|l2tpeth\|macsec\|peth\|ppp\|pppoe\|pptp\|sstp\|tun\|veth\|vti\|vtun\|vxlan\|wg\|wlan\|wwan)([0-9]?)(\\*?)(.+)?\|(\!?)lo)$ or the VyOS format vrf-name. |
| `load_balance_backend` | map of objects | Translated IP address. Key rule: the VyOS format ipv4-address. See the section below. |
| `load_balance_hash` | set of string | Define the parameters of the packet header to apply the hashing. Rule: the pattern ^(?:(source-address\|destination-address\|source-port\|destination-port\|random))$. VyOS default: `random`. |
| `log` | bool | Log packets hitting this rule. |
| `packet_type` | string | Packet type. Rule: the pattern ^(?:(broadcast\|host\|multicast\|other))$. |
| `protocol` | string | Protocol to NAT. VyOS default: `all`. |
| `source_address` | string | IP address, subnet, or range. |
| `source_fqdn` | string | Fully qualified domain name. Rule: the VyOS format fqdn. |
| `source_group_address_group` | string | Group of addresses. |
| `source_group_domain_group` | string | Group of domains. |
| `source_group_mac_group` | string | Group of MAC addresses. |
| `source_group_network_group` | string | Group of networks. |
| `source_group_port_group` | string | Group of ports. |
| `source_port` | string | Port number. |
| `translation_address` | string | IP address, subnet, or range. |
| `translation_options_address_mapping` | string | Address mapping options. Rule: the pattern ^(?:(persistent\|random))$. VyOS default: `random`. |
| `translation_options_port_mapping` | string | Port mapping options. Rule: the pattern ^(?:(random\|none))$. VyOS default: `none`. |
| `translation_port` | string | Port number. |
| `translation_redirect` | object | Redirect to local host. See the section below. |

### `load_balance_backend.<key>`

| Attribute | Type | Description |
|---|---|---|
| `weight` | string, required | Set probability for this output value. |

### `translation_redirect`

| Attribute | Type | Description |
|---|---|---|
| `port` | string | Port number. |
