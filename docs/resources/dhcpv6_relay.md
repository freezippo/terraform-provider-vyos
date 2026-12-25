---
page_title: "vyos_dhcpv6_relay Resource"
subcategory: "Services"
description: |-
  Sends the DHCPv6 requests of a network to a DHCPv6 server in a different network.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_dhcpv6_relay

Sends the DHCPv6 requests of a network to a DHCPv6 server in a different network.

VyOS path: `service dhcpv6-relay`

## Example Usage

```hcl
resource "vyos_dhcpv6_relay" "main" {
  listen_interfaces   = { eth1 = {} }
  upstream_interfaces = { eth2 = { addresses = ["2001:db8:100::67"] } }
}
```

## Dependencies

VyOS needs these items first. Refer to them, or write `depends_on`:

- The interfaces. Each interface must have a global IPv6 address.

## Notes

- A router has only one resource of this type.

## Schema

### Required

- `listen_interfaces` (Map of Object) Interface for DHCPv6 Relay Agent to listen for requests. See the [nested schema](#nested--listen_interfaces).
- `upstream_interfaces` (Map of Object) Interface for DHCPv6 Relay Agent forward requests out. See the [nested schema](#nested--upstream_interfaces).

### Optional

- `disable` (Boolean) Disable instance.
- `max_hop_count` (Number) Maximum hop count for which requests will be processed. Value: 1 to 255. VyOS default: `10`.
- `use_interface_id_option` (Boolean) Option to set DHCPv6 interface-ID option.

<a id="nested--listen_interfaces"></a>
### Nested schema for `listen_interfaces.<key>`

Optional:

- `address` (String) IPv6 address on listen-interface listen for requests on. Value: an IPv6 address.

<a id="nested--upstream_interfaces"></a>
### Nested schema for `upstream_interfaces.<key>`

Required:

- `addresses` (Set of String) IPv6 address to forward requests to. Value: an IPv6 address.

## Import

The ID is always `service dhcpv6-relay`.

```bash
tofu import vyos_dhcpv6_relay.main 'service dhcpv6-relay'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_dhcpv6_relay.main
  id = "service dhcpv6-relay"
}
```

## Related documents

- [`vyos_dhcp_relay`](dhcp_relay.md)
