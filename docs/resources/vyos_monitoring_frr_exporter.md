# vyos_monitoring_frr_exporter

<!-- cmd/gen makes this file. Do not change it. -->

VyOS path: `service monitoring prometheus frr-exporter`

## Import

```bash
tofu import vyos_monitoring_frr_exporter.example 'service monitoring prometheus frr-exporter'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `listen_addresses` | set of string | Local IP addresses to listen on. |
| `port` | number | Port of the exporter. VyOS default: `9342`. |
| `vrf` | string | VRF instance name. |
