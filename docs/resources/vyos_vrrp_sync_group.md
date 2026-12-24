# vyos_vrrp_sync_group

<!-- cmd/gen makes this file. Do not change it. -->

VRRP sync group.

VyOS path: `high-availability vrrp sync-group {name}`

The destroy operation also removes `high-availability vrrp sync-group`, if it has no other content.

## Import

```bash
tofu import vyos_vrrp_sync_group.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | VRRP sync group. A change replaces the resource. |
| `health_check_failure_count` | string | Health check failure count required for transition to fault. VyOS default: `3`. |
| `health_check_interval` | string | Health check execution interval in seconds. VyOS default: `60`. |
| `health_check_ping` | string | ICMP ping health check. Rule: the VyOS format ip-address. |
| `health_check_script` | string | Health check script file. |
| `members` | set of string, required | Sync group member. |
| `transition_script_backup` | string | Script to run on VRRP state transition to backup. |
| `transition_script_fault` | string | Script to run on VRRP state transition to fault. |
| `transition_script_master` | string | Script to run on VRRP state transition to master. |
| `transition_script_stop` | string | Script to run on VRRP state transition to stop. |
