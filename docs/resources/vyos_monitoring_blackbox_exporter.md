---
page_title: "vyos_monitoring_blackbox_exporter Resource"
subcategory: "Services"
description: |-
  Starts the Prometheus exporter that examines other systems with ICMP and DNS from the router.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_monitoring_blackbox_exporter

Starts the Prometheus exporter that examines other systems with ICMP and DNS from the router.

VyOS path: `service monitoring prometheus blackbox-exporter`

## Example Usage

```hcl
resource "vyos_monitoring_blackbox_exporter" "main" {
  listen_addresses = ["10.0.0.1"]

  icmp_modules = {
    ping4 = { preferred_ip_protocol = "ipv4", timeout = 3 }
  }
  dns_modules = {
    website = { query_name = "www.example.com", query_type = "A" }
  }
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

- `dns_modules` (Map of Object) Name of the DNS module. See the [nested schema](#nested--dns_modules).
- `icmp_modules` (Map of Object) Name of the ICMP module. See the [nested schema](#nested--icmp_modules).
- `listen_addresses` (Set of String) Local IP addresses to listen on.
- `port` (Number) Port of the exporter. VyOS default: `9115`.
- `vrf` (String) VRF instance name.

<a id="nested--dns_modules"></a>
### Nested schema for `dns_modules.<key>`

Required:

- `query_name` (String) Name to resolve.

Optional:

- `ip_protocol_fallback` (Boolean) Permit the other IP protocol.
- `preferred_ip_protocol` (String) Preferred IP protocol, ipv4 or ipv6. VyOS default: `ip6`.
- `query_type` (String) DNS record type. VyOS default: `ANY`.
- `timeout` (Number) Timeout in seconds. VyOS default: `5`.

<a id="nested--icmp_modules"></a>
### Nested schema for `icmp_modules.<key>`

Optional:

- `ip_protocol_fallback` (Boolean) Permit the other IP protocol.
- `preferred_ip_protocol` (String) Preferred IP protocol, ipv4 or ipv6. VyOS default: `ip6`.
- `timeout` (Number) Timeout in seconds. VyOS default: `5`.

## Import

The ID is always `service monitoring prometheus blackbox-exporter`.

```bash
tofu import vyos_monitoring_blackbox_exporter.main 'service monitoring prometheus blackbox-exporter'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_monitoring_blackbox_exporter.main
  id = "service monitoring prometheus blackbox-exporter"
}
```

## Related documents

- [`vyos_monitoring_node_exporter`](vyos_monitoring_node_exporter.md)
