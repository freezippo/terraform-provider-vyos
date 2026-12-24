# vyos_virtual_server

<!-- cmd/gen makes this file. Do not change it. -->

Load-balancing virtual server alias.

VyOS path: `high-availability virtual-server {name}`

The destroy operation also removes `high-availability`, if it has no other content.

## Import

```bash
tofu import vyos_virtual_server.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | Load-balancing virtual server alias. A change replaces the resource. |
| `address` | string | IP address. Rule: the VyOS format ip-address. |
| `algorithm` | string | Schedule algorithm (default - least-connection). Rule: the pattern ^(?:(round-robin\|weighted-round-robin\|least-connection\|weighted-least-connection\|source-hashing\|destination-hashing\|locality-based-least-connection))$. VyOS default: `least-connection`. |
| `delay_loop` | number | Interval between health-checks (in seconds). Rule: the range 1 to 3600. VyOS default: `10`. |
| `forward_method` | string | Forwarding method. Rule: the pattern ^(?:(direct\|nat\|tunnel))$. VyOS default: `nat`. |
| `fwmark` | number | Match fwmark value. Rule: the range 1 to 2147483647. |
| `persistence_timeout` | number | Timeout for persistent connections. Rule: the range 1 to 86400. VyOS default: `300`. |
| `port` | number | Port number used by connection. Rule: Port number must be in range 0 to 65535. |
| `protocol` | string | Protocol for port checks. Rule: the pattern ^(?:(tcp\|udp))$. VyOS default: `tcp`. |
| `real_servers` | map of objects, required | Real server address. See the section below. |

### `real_servers.<key>`

| Attribute | Type | Description |
|---|---|---|
| `connection_timeout` | number | Server connection timeout. Rule: the range 1 to 86400. |
| `health_check_script` | string | Health check script file. |
| `port` | number, required | Port number used by connection. Rule: Port number must be in range 0 to 65535. |
