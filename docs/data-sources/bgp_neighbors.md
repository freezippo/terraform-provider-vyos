---
page_title: "vyos_bgp_neighbors Data Source"
subcategory: "Dynamic routing"
description: |-
  Reads the state of the BGP sessions.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_bgp_neighbors (Data Source)

Reads the state of the BGP sessions.

## Example Usage

```hcl
check "bgp" {
  data "vyos_bgp_neighbors" "current" {
    wait_for_established = ["10.0.255.2"]
    timeout              = "2m"
  }

  assert {
    condition     = data.vyos_bgp_neighbors.current.neighbors["10.0.255.2"].address_families["ipv4Unicast"].accepted_prefixes > 0
    error_message = "The BGP session is established, but the router accepted no prefix."
  }
}
```

## Notes

- Set `depends_on` to the neighbor resource. Without it, OpenTofu can read the state before it configures the session.
- The result does not contain the uptime, because it changes continuously.
- If `parameters_ebgp_requires_policy` is set in `vyos_bgp`, `accepted_prefixes` of an external neighbor stays 0 until the neighbor has an import policy.

## Schema

### Optional

- `timeout` (String) Time limit of wait\_for\_established, for example 90s or 5m. After this time, the data source gives an error. Default: 60s.
- `vrf` (String) Name of the VRF. Without this attribute, the data source reads the default VRF.
- `wait_for_established` (Set of String) Neighbors, for example ["192.0.2.1"]. The data source waits until the session with each of them is established.

### Read-Only

- `neighbors` (Map of Object) State of the neighbors. The map key is the address, or the interface of an unnumbered session. The map is empty if BGP is not configured. See the [nested schema](#nested--neighbors).

<a id="nested--neighbors"></a>
### Nested schema for `neighbors.<key>`

Read-Only:

- `address_families` (Map of Object) Prefixes of each address family. The map key is the name from FRR, for example ipv4Unicast or ipv6Unicast. See the [nested schema](#nested--neighbors--address_families).
- `description` (String) Description from the configuration.
- `established` (Boolean) The state is Established.
- `local_as` (Number) AS number of this router for the session.
- `remote_as` (Number) AS number of the neighbor. The value can be 0 before the first session if the configuration has no number, for example external.
- `remote_router_id` (String) Router ID of the neighbor. The value is 0.0.0.0 before the first session.
- `state` (String) State of the session: Idle, Connect, Active, OpenSent, OpenConfirm or Established.

<a id="nested--neighbors--address_families"></a>
### Nested schema for `neighbors.<key>.address_families.<key>`

Read-Only:

- `accepted_prefixes` (Number) Number of the prefixes that the router accepted from the neighbor.
- `sent_prefixes` (Number) Number of the prefixes that the router sent to the neighbor.

## Related documents

- [`vyos_bgp`](../resources/bgp.md)
- [`vyos_bgp_neighbor`](../resources/bgp_neighbor.md)
- [`vyos_vrf_bgp`](../resources/vrf_bgp.md)
- [Guide: VPN and BGP with checks](../guides/vpn-with-checks.md)
- [Guide: Solve problems with data sources](../guides/data-source-recipes.md)
