---
page_title: "vyos_segment_routing Resource"
subcategory: "Dynamic routing"
description: |-
  Configures segment routing with IPv6 (SRv6) and its locators.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_segment_routing

Configures segment routing with IPv6 (SRv6) and its locators.

VyOS path: `protocols segment-routing`

## Example Usage

```hcl
resource "vyos_segment_routing" "core" {
  interfaces = { eth2 = { srv6 = {} } }

  srv6_locators = {
    # The prefix length is block_len + node_len. The default is 40 + 24.
    main = { prefix = "2001:db8:1:1::/64" }
    usid = { prefix = "2001:db8:2::/48", block_len = 32, node_len = 16, behavior_usid = true }
  }

  srv6_encapsulation_source_address = "2001:db8:ffff::1"
}
```

## Notes

- A router has only one resource of this type.
- The prefix length of a locator must be `block_len` + `node_len`. The default is 40 + 24, thus `/64`. The format `usid-f3216` needs 32 + 16. The provider gives an error for an incorrect length. VyOS accepts it, but then rejects each subsequent commit that changes the routing.

## Schema

### Optional

- `interfaces` (Map of Object) Interface specific Segment Routing options. See the [nested schema](#nested--interfaces).
- `srv6_encapsulation_source_address` (String) IPv6 address used to initiate connection.
- `srv6_locators` (Map of Object) Segment Routing SRv6 locator. Map key: a name with letters, digits, `-` and `_`. See the [nested schema](#nested--srv6_locators).

<a id="nested--interfaces"></a>
### Nested schema for `interfaces.<key>`

Optional:

- `srv6` (Object) Accept SR-enabled IPv6 packets on this interface. See the [nested schema](#nested--interfaces--srv6).

<a id="nested--interfaces--srv6"></a>
### Nested schema for `interfaces.<key>.srv6`

Optional:

- `hmac` (String) Define HMAC policy for ingress SR-enabled packets on this interface. Values: `accept`, `drop` or `ignore`. VyOS default: `accept`.

<a id="nested--srv6_locators"></a>
### Nested schema for `srv6_locators.<key>`

Required:

- `prefix` (String) SRv6 locator prefix. Value: an IPv6 network, for example `2001:db8::/32`.

Optional:

- `behavior_usid` (Boolean) Set SRv6 behavior uSID.
- `block_len` (Number) Configure SRv6 locator block length in bits. Value: 16 to 64. VyOS default: `40`.
- `format` (String) SRv6 SID format.
- `func_bits` (Number) Configure SRv6 locator function length in bits. Value: 0 to 64. VyOS default: `16`.
- `node_len` (Number) Configure SRv6 locator node length in bits. Value: 16 to 64. VyOS default: `24`.

## Import

The ID is always `protocols segment-routing`.

```bash
tofu import vyos_segment_routing.core 'protocols segment-routing'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_segment_routing.core
  id = "protocols segment-routing"
}
```

## Related documents

- [`vyos_isis`](vyos_isis.md)
