---
page_title: "vyos_dhcp_relay Resource"
subcategory: "Services"
description: |-
  Sends the DHCP requests of a network to a DHCP server in a different network.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_dhcp_relay

Sends the DHCP requests of a network to a DHCP server in a different network.

VyOS path: `service dhcp-relay`

## Example Usage

```hcl
resource "vyos_dhcp_relay" "main" {
  listen_interfaces   = ["eth1", "eth1.10"]
  upstream_interfaces = ["eth2"]
  servers             = ["10.0.100.67"]
}
```

## Dependencies

VyOS needs these items first. Refer to them, or write `depends_on`:

- The interfaces

## Notes

- A router has only one resource of this type.

## Schema

### Required

- `servers` (Set of String) DHCP server address. Value: an IPv4 address.

### Optional

- `disable` (Boolean) Disable instance.
- `interfaces` (Set of String) Interface to use.
- `listen_interfaces` (Set of String) Interface for DHCP Relay Agent to listen for requests.
- `relay_options_hop_count` (Number) Policy to discard packets that have reached specified hop-count. Value: 1 to 255. VyOS default: `10`.
- `relay_options_max_size` (Number) Maximum packet size to send to a DHCPv4/BOOTP server. Value: 64 to 1400. VyOS default: `576`.
- `relay_options_relay_agents_packets` (String) Policy to handle incoming DHCPv4 packets which already contain relay agent options. Values: `append`, `replace`, `forward` or `discard`. VyOS default: `forward`.
- `upstream_interfaces` (Set of String) Interface for DHCP Relay Agent forward requests out.

## Import

The ID is always `service dhcp-relay`.

```bash
tofu import vyos_dhcp_relay.main 'service dhcp-relay'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_dhcp_relay.main
  id = "service dhcp-relay"
}
```

## Related documents

- [`vyos_dhcpv6_relay`](vyos_dhcpv6_relay.md)
- [`vyos_dhcp_server_network`](vyos_dhcp_server_network.md)
