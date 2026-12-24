# vyos_vrrp_group

<!-- cmd/gen makes this file. Do not change it. -->

VRRP group.

VyOS path: `high-availability vrrp group {name}`

The destroy operation also removes `high-availability`, if it has no other content.

## Import

```bash
tofu import vyos_vrrp_group.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | VRRP group. A change replaces the resource. |
| `addresses` | map of objects, required | Virtual IP address. Key rule: the VyOS format ip-host or the VyOS format ip-address. See the section below. |
| `advertise_interval` | number | Advertise interval. Rule: the range 1 to 255. VyOS default: `1`. |
| `authentication_password` | string, sensitive | VRRP password. Rule: Password must not be longer than 8 characters. |
| `authentication_type` | string | Authentication type. Rule: Authentication type must be plaintext-password or ah. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `disable` | bool | Disable instance. |
| `excluded_addresses` | map of objects | Virtual address (If you need additional IPv4 and IPv6 in same group). Key rule: the VyOS format ip-host or the VyOS format ip-address. See the section below. |
| `garp_interval` | string | Interval between Gratuitous ARP. VyOS default: `0`. |
| `garp_master_delay` | number | Delay for second set of gratuitous ARPs after transition to master. Rule: the range 1 to 1000. VyOS default: `5`. |
| `garp_master_refresh` | number | Minimum time interval for refreshing gratuitous ARPs while beeing master. Rule: the range 1 to 255. VyOS default: `5`. |
| `garp_master_refresh_repeat` | number | Number of gratuitous ARP messages to send at a time while beeing master. Rule: the range 1 to 255. VyOS default: `1`. |
| `garp_master_repeat` | number | Number of gratuitous ARP messages to send at a time after transition to master. Rule: the range 1 to 255. VyOS default: `5`. |
| `health_check_failure_count` | string | Health check failure count required for transition to fault. VyOS default: `3`. |
| `health_check_interval` | string | Health check execution interval in seconds. VyOS default: `60`. |
| `health_check_ping` | string | ICMP ping health check. Rule: the VyOS format ip-address. |
| `health_check_script` | string | Health check script file. |
| `hello_source_address` | string | VRRP hello source address. Rule: the VyOS format ip-address. |
| `interface` | string, required | Interface to use. |
| `no_preempt` | bool | Disable master preemption. |
| `peer_addresses` | set of string | Unicast VRRP peer address. Rule: the VyOS format ip-address. |
| `preempt_delay` | number | Preempt delay (in seconds). Rule: the range 0 to 1000. VyOS default: `0`. |
| `priority` | number | Router priority. Rule: the range 1 to 255. VyOS default: `100`. |
| `rfc3768_compatibility` | bool | Use VRRP virtual MAC address as per RFC3768. |
| `track_exclude_vrrp_interface` | bool | Disable track state of main interface. |
| `track_interfaces` | set of string | Interface name state check. |
| `transition_script_backup` | string | Script to run on VRRP state transition to backup. |
| `transition_script_fault` | string | Script to run on VRRP state transition to fault. |
| `transition_script_master` | string | Script to run on VRRP state transition to master. |
| `transition_script_stop` | string | Script to run on VRRP state transition to stop. |
| `vrid` | number, required | Virtual router identifier. Rule: the range 1 to 255. |

### `addresses.<key>`

| Attribute | Type | Description |
|---|---|---|
| `interface` | string | Interface to use. |

### `excluded_addresses.<key>`

| Attribute | Type | Description |
|---|---|---|
| `interface` | string | Interface to use. |
