# vyos_vrf

<!-- cmd/gen makes this file. Do not change it. -->

Virtual Routing and Forwarding instance.

VyOS path: `vrf name {name}`

## Import

```bash
tofu import vyos_vrf.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | Virtual Routing and Forwarding instance. A change replaces the resource. Rule: VRF instance name must be 15 characters or less and can not be named as regular network interfaces. A name must starts from a letter. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `disable` | bool | Administratively disable interface. |
| `ip_disable_forwarding` | bool | Disable IP forwarding on this interface. |
| `ip_nht_no_resolve_via_default` | bool | Do not resolve via default route. |
| `ip_protocol` | map of objects | Filter routing info exchanged between routing protocol and zebra. Key rule: the pattern ^(?:(any\|babel\|bgp\|connected\|eigrp\|isis\|kernel\|ospf\|rip\|static\|table))$. See the section below. |
| `ipv6_disable_forwarding` | bool | Disable IP forwarding on this interface. |
| `ipv6_nht_no_resolve_via_default` | bool | Do not resolve via default route. |
| `ipv6_protocol` | map of objects | Filter routing info exchanged between routing protocol and zebra. Key rule: the pattern ^(?:(any\|babel\|bgp\|connected\|isis\|kernel\|ospfv3\|ripng\|static\|table))$. See the section below. |
| `table` | number, required | Routing table associated with this instance. Rule: VRF routing table must be in range from 100 to 65535. |
| `vni` | number | Virtual Network Identifier. Rule: the range 0 to 16777214. |

### `ip_protocol.<key>`

| Attribute | Type | Description |
|---|---|---|
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |

### `ipv6_protocol.<key>`

| Attribute | Type | Description |
|---|---|---|
| `route_map` | string | Specify route-map name to use. Rule: Name of route-map can only contain alpha-numeric letters, hyphen and underscores. |
