# vyos_monitoring_node_exporter

<!-- cmd/gen makes this file. Do not change it. -->

VyOS path: `service monitoring prometheus node-exporter`

## Import

```bash
tofu import vyos_monitoring_node_exporter.example 'service monitoring prometheus node-exporter'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `collectors_textfile` | bool | Enable the textfile collector. |
| `listen_addresses` | set of string | Local IP addresses to listen on. |
| `port` | number | Port of the exporter. VyOS default: `9100`. |
| `vrf` | string | VRF instance name. |
