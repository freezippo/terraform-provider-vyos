# vyos_vrrp_global

<!-- cmd/gen makes this file. Do not change it. -->

High availability settings.

VyOS path: `high-availability`

This resource manages only the attributes below. It ignores all other nodes of the path. The destroy operation removes only these attributes.

## Import

```bash
tofu import vyos_vrrp_global.example 'high-availability'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `disable` | bool | Disable instance. |
| `vrrp_global_parameters_garp_interval` | string | Interval between Gratuitous ARP. VyOS default: `0`. |
| `vrrp_global_parameters_garp_master_delay` | number | Delay for second set of gratuitous ARPs after transition to master. Rule: the range 1 to 1000. VyOS default: `5`. |
| `vrrp_global_parameters_garp_master_refresh` | number | Minimum time interval for refreshing gratuitous ARPs while beeing master. Rule: the range 1 to 255. VyOS default: `5`. |
| `vrrp_global_parameters_garp_master_refresh_repeat` | number | Number of gratuitous ARP messages to send at a time while beeing master. Rule: the range 1 to 255. VyOS default: `1`. |
| `vrrp_global_parameters_garp_master_repeat` | number | Number of gratuitous ARP messages to send at a time after transition to master. Rule: the range 1 to 255. VyOS default: `5`. |
| `vrrp_global_parameters_startup_delay` | number | Time VRRP startup process (in seconds). Rule: the range 1 to 600. |
| `vrrp_global_parameters_version` | number | Default VRRP version to use, IPv6 always uses VRRP version 3. Rule: the range 2 to 3. |
| `vrrp_snmp` | bool | Enable SNMP. |
