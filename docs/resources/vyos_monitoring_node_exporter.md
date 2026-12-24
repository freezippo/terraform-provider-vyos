---
page_title: "vyos_monitoring_node_exporter Resource"
subcategory: "Services"
description: |-
  Starts the Prometheus exporter for the operating system, for example CPU, memory and interfaces.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_monitoring_node_exporter

Starts the Prometheus exporter for the operating system, for example CPU, memory and interfaces.

VyOS path: `service monitoring prometheus node-exporter`

## Example Usage

```hcl
resource "vyos_monitoring_node_exporter" "main" {
  listen_addresses = ["10.0.0.1"]
  port             = 9100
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

- `collectors_textfile` (Boolean) Enable the textfile collector.
- `listen_addresses` (Set of String) Local IP addresses to listen on.
- `port` (Number) Port of the exporter. VyOS default: `9100`.
- `vrf` (String) VRF instance name.

## Import

The ID is always `service monitoring prometheus node-exporter`.

```bash
tofu import vyos_monitoring_node_exporter.main 'service monitoring prometheus node-exporter'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_monitoring_node_exporter.main
  id = "service monitoring prometheus node-exporter"
}
```

## Related documents

- [`vyos_monitoring_frr_exporter`](vyos_monitoring_frr_exporter.md)
- [`vyos_monitoring_blackbox_exporter`](vyos_monitoring_blackbox_exporter.md)
- [`vyos_monitoring_telegraf`](vyos_monitoring_telegraf.md)
