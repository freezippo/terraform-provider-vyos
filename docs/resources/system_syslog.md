---
page_title: "vyos_system_syslog Resource"
subcategory: "System"
description: |-
  Configures the local log and sends the log messages to remote servers.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_system_syslog

Configures the local log and sends the log messages to remote servers.

VyOS path: `system syslog`

## Example Usage

```hcl
resource "vyos_system_syslog" "main" {
  local_facility = {
    all    = { level = "info" }
    local7 = { level = "debug" }
  }

  remote = {
    "10.0.0.70" = {
      protocol = "tcp"
      port     = 514
      facility = { all = { level = "info" } } # "err" sends only the errors
    }
  }
}
```

## Dependencies

VyOS needs these items first. Refer to them, or write `depends_on`:

- The PKI resources, if you use TLS

## Notes

- A router has only one resource of this type.
- A new VyOS installation contains this configuration. Import it first.
- Each server in `remote` needs `facility`, and each facility needs `level`. Without `facility`, VyOS sends nothing to the server. Without `level`, it sends only errors, and thus no firewall log. VyOS gives no error for this, but the provider does. If you want only the errors, write `level = "err"`.
- The firewall logs a packet only if the rule has `log = true`, or if the chain has `default_log = true`. The level of these messages is usually lower than `err`.
- For Grafana Loki, send the messages to a collector with a syslog input, for example Grafana Alloy or Vector.
- With `tls`, the default `auth_mode` is `anon`: VyOS encrypts the messages, but does not examine the server. Set `auth_mode` and `ca_certificate`.

## Schema

### Optional

- `console_facility` (Map of Object) Facility for logging. Map key: `auth`, `authpriv`, `cron`, `daemon`, `kern`, `lpr`, `mail`, `mark`, `news`, `syslog`, `user`, `uucp`, `local0`, `local1`, `local2`, `local3`, `local4`, `local5`, `local6`, `local7` or `all`. See the [nested schema](#nested--console_facility).
- `local_facility` (Map of Object) Facility for logging. See the [nested schema](#nested--local_facility).
- `marker_disable` (Boolean) Do not write marker messages.
- `marker_interval` (Number) Time between two marker messages in seconds. VyOS default: `1200`.
- `preserve_fqdn` (Boolean) Write the full domain name of the host in the messages.
- `remote` (Map of Object) Remote server that gets the log messages. See the [nested schema](#nested--remote).

<a id="nested--console_facility"></a>
### Nested schema for `console_facility.<key>`

Optional:

- `level` (String) Logging level. Values: `emerg`, `alert`, `crit`, `err`, `warning`, `notice`, `info`, `debug` or `all`. VyOS default: `err`.

<a id="nested--local_facility"></a>
### Nested schema for `local_facility.<key>`

Required:

- `level` (String) Lowest severity of the messages, for example info, err or debug. VyOS default: `err`.

<a id="nested--remote"></a>
### Nested schema for `remote.<key>`

Required:

- `facility` (Map of Object) Facility for logging. See the [nested schema](#nested--remote--facility).

Optional:

- `format_include_timezone` (Boolean) Write the time zone in the messages.
- `format_octet_counted` (Boolean) Send the length of each message. This lets a message contain line breaks.
- `port` (Number) Port of the server. VyOS default: `514`.
- `protocol` (String) Protocol: udp or tcp. VyOS default: `udp`.
- `source_address` (String) Source address of the messages.
- `tls` (Object) TLS options for the connection to the server. See the [nested schema](#nested--remote--tls).
- `vrf` (String) VRF of the connection.

<a id="nested--remote--facility"></a>
### Nested schema for `remote.<key>.facility.<key>`

Required:

- `level` (String) Lowest severity of the messages, for example info, err or debug. VyOS default: `err`.

<a id="nested--remote--tls"></a>
### Nested schema for `remote.<key>.tls`

Optional:

- `auth_mode` (String) Authentication of the server: anon, fingerprint, certvalid or name. VyOS default: `anon`.
- `ca_certificate` (String) Name of the PKI certificate authority.
- `certificate` (String) Name of the PKI certificate of this router.
- `permitted_peers` (Set of String) Fingerprints or names of the permitted servers.

## Import

The ID is always `system syslog`.

```bash
tofu import vyos_system_syslog.main 'system syslog'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_system_syslog.main
  id = "system syslog"
}
```
