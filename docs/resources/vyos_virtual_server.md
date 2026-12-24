---
page_title: "vyos_virtual_server Resource"
subcategory: "High availability"
description: |-
  Distributes TCP or UDP connections to many servers (layer 4).
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_virtual_server

Distributes TCP or UDP connections to many servers (layer 4). VyOS removes a server that does not reply.

VyOS path: `high-availability virtual-server {name}`

> **Warning:** A virtual server with port 443 on the management address also takes the traffic to the HTTPS API.

## Example Usage

```hcl
# Layer 4 load balancing with keepalived.
resource "vyos_virtual_server" "dns" {
  name       = "dns"
  address    = "10.0.0.53"
  port       = 53
  protocol   = "udp"
  algorithm  = "round-robin"
  delay_loop = 10

  real_servers = {
    "10.0.10.53" = { port = 53 }
    "10.0.10.54" = { port = 53 }
  }
}
```

## Notes

- The destroy operation also removes `high-availability`, if it has no other content.

## Schema

### Required

- `name` (String) Load-balancing virtual server alias. A change replaces the resource.
- `real_servers` (Map of Object) Real server address. See the [nested schema](#nested--real_servers).

### Optional

- `address` (String) IP address. Value: an IP address.
- `algorithm` (String) Schedule algorithm (default - least-connection). Values: `round-robin`, `weighted-round-robin`, `least-connection`, `weighted-least-connection`, `source-hashing`, `destination-hashing` or `locality-based-least-connection`. VyOS default: `least-connection`.
- `delay_loop` (Number) Interval between health-checks (in seconds). Value: 1 to 3600. VyOS default: `10`.
- `forward_method` (String) Forwarding method. Values: `direct`, `nat` or `tunnel`. VyOS default: `nat`.
- `fwmark` (Number) Match fwmark value. Value: 1 to 2147483647.
- `persistence_timeout` (Number) Timeout for persistent connections. Value: 1 to 86400. VyOS default: `300`.
- `port` (Number) Port number used by connection. Value: 0 to 65535.
- `protocol` (String) Protocol for port checks. Values: `tcp` or `udp`. VyOS default: `tcp`.

<a id="nested--real_servers"></a>
### Nested schema for `real_servers.<key>`

Required:

- `port` (Number) Port number used by connection. Value: 0 to 65535.

Optional:

- `connection_timeout` (Number) Server connection timeout. Value: 1 to 86400.
- `health_check_script` (String) Health check script file.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_virtual_server.dns 'dns'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_virtual_server.dns
  id = "dns"
}
```

## Related documents

- [`vyos_haproxy`](vyos_haproxy.md)
- [`vyos_vrrp_group`](vyos_vrrp_group.md)
