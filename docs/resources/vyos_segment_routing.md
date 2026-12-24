# vyos_segment_routing

<!-- cmd/gen makes this file. Do not change it. -->

Segment Routing.

VyOS path: `protocols segment-routing`

## Import

```bash
tofu import vyos_segment_routing.example 'protocols segment-routing'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `interfaces` | map of objects | Interface specific Segment Routing options. See the section below. |
| `srv6_encapsulation_source_address` | string | IPv6 address used to initiate connection. |
| `srv6_locators` | map of objects | Segment Routing SRv6 locator. Key rule: the pattern ^(?:[-_a-zA-Z0-9]+)$. See the section below. |

### `interfaces.<key>`

| Attribute | Type | Description |
|---|---|---|
| `srv6` | object | Accept SR-enabled IPv6 packets on this interface. See the section below. |

### `interfaces.<key>.srv6`

| Attribute | Type | Description |
|---|---|---|
| `hmac` | string | Define HMAC policy for ingress SR-enabled packets on this interface. Rule: the pattern ^(?:(accept\|drop\|ignore))$. VyOS default: `accept`. |

### `srv6_locators.<key>`

| Attribute | Type | Description |
|---|---|---|
| `behavior_usid` | bool | Set SRv6 behavior uSID. |
| `block_len` | number | Configure SRv6 locator block length in bits. Rule: the range 16 to 64. VyOS default: `40`. |
| `format` | string | SRv6 SID format. |
| `func_bits` | number | Configure SRv6 locator function length in bits. Rule: the range 0 to 64. VyOS default: `16`. |
| `node_len` | number | Configure SRv6 locator node length in bits. Rule: the range 16 to 64. VyOS default: `24`. |
| `prefix` | string, required | SRv6 locator prefix. Rule: the VyOS format ipv6-prefix. |
