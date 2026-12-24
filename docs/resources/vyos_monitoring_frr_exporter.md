---
page_title: "vyos_monitoring_frr_exporter Resource"
subcategory: "Services"
description: |-
  Starts the Prometheus exporter for the routing protocols, for example the BGP sessions.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_monitoring_frr_exporter

Starts the Prometheus exporter for the routing protocols, for example the BGP sessions.

VyOS path: `service monitoring prometheus frr-exporter`

## Example Usage

```hcl
resource "vyos_monitoring_frr_exporter" "main" {
  listen_addresses = ["10.0.0.1"]
  port             = 9342
}
```

## Dependencies

VyOS needs these items first. Refer to them, or write `depends_on`:

- An interface with the listen address

## Notes

- A router has only one resource of this type.
- The exporter has no authentication. Listen only on an internal address, or limit the access with `vyos_firewall_ipv4_input`.

## Schema

### Optional

- `listen_addresses` (Set of String) Local IP addresses to listen on.
- `port` (Number) Port of the exporter. VyOS default: `9342`.
- `vrf` (String) VRF instance name.

## Import

The ID is always `service monitoring prometheus frr-exporter`.

```bash
tofu import vyos_monitoring_frr_exporter.main 'service monitoring prometheus frr-exporter'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_monitoring_frr_exporter.main
  id = "service monitoring prometheus frr-exporter"
}
```

## Related documents

- [`vyos_monitoring_node_exporter`](vyos_monitoring_node_exporter.md)
- [`vyos_bgp`](vyos_bgp.md)
