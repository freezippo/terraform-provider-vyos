---
page_title: "vyos_monitoring_telegraf Resource"
subcategory: "Services"
description: |-
  Sends the metrics of the router to InfluxDB, or gives them to Prometheus.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_monitoring_telegraf

Sends the metrics of the router to InfluxDB, or gives them to Prometheus.

VyOS path: `service monitoring telegraf`

## Example Usage

```hcl
resource "vyos_monitoring_telegraf" "main" {
  influxdb = {
    url                         = "https://influx.example.com"
    port                        = 8086
    bucket                      = "routers"
    authentication_organization = "example"
    authentication_token        = var.influxdb_token
  }
}
```

Declare `var.influxdb_token` as an input variable with `sensitive = true`. Do not write secrets in the configuration.

## Notes

- A router has only one resource of this type.
- VyOS 1.5 accepts only InfluxDB tokens with 88 characters that end with `==`. The organization name must have 3 to 51 characters, start with a letter, and must not contain a space or the digit 0.

## Schema

### Optional

- `influxdb` (Object) Output plugin InfluxDB. See the [nested schema](#nested--influxdb).
- `prometheus_client` (Object) Output plugin Prometheus client. See the [nested schema](#nested--prometheus_client).
- `sources` (Set of String) Source parameters for monitoring. Values: `all`, `hardware-utilization`, `logs`, `network`, `system` or `telegraf`. VyOS default: `all`.
- `vrf` (String) VRF instance name. Value: a VRF name.

<a id="nested--influxdb"></a>
### Nested schema for `influxdb`

Required:

- `authentication_organization` (String) Authentication organization for InfluxDB v2. Rule: Organization name must be alphanumeric and can contain hyphens, underscores and at symbol.
- `authentication_token` (String, Sensitive) Authentication token for InfluxDB v2. Rule: Token must be 88 characters long and must contain only [a-zA-Z0-9-\_] and '==' characters.
- `url` (String) Remote URL.

Optional:

- `bucket` (String) Remote bucket. VyOS default: `main`.
- `port` (Number) Port number used by connection. Value: 1 to 65535. VyOS default: `8086`.

<a id="nested--prometheus_client"></a>
### Nested schema for `prometheus_client`

Optional:

- `allow_from` (Set of String) Networks allowed to query this server. Value: a network, for example `192.0.2.0/24`.
- `authentication_password` (String, Sensitive) Authentication password.
- `authentication_username` (String) Authentication username.
- `listen_address` (String) Local IP addresses to listen on.
- `metric_version` (Number) Metric version control mapping from Telegraf to Prometheus format. Value: 1 to 2. VyOS default: `2`.
- `port` (Number) Port number used by connection. Value: 1 to 65535. VyOS default: `9273`.

## Import

The ID is always `service monitoring telegraf`.

```bash
tofu import vyos_monitoring_telegraf.main 'service monitoring telegraf'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_monitoring_telegraf.main
  id = "service monitoring telegraf"
}
```

## Related documents

- [`vyos_monitoring_node_exporter`](vyos_monitoring_node_exporter.md)
