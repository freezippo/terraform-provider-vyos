# vyos_system

<!-- cmd/gen makes this file. Do not change it. -->

System parameters.

VyOS path: `system`

This resource manages only the attributes below. It ignores all other nodes of the path. The destroy operation removes only these attributes.

## Import

```bash
tofu import vyos_system.example 'system'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `domain_name` | string | System domain name. Rule: the VyOS format fqdn. |
| `domain_search` | list of string | Domain Name Server (DNS) domain completion order. Rule: Invalid domain name (RFC 1123 section 2). May only contain letters, numbers and period. |
| `host_name` | string, required | System host name (default: vyos). Rule: the pattern ^(?:[A-Za-z0-9][-.A-Za-z0-9]\*[A-Za-z0-9])$. |
| `name_servers` | list of string | System Domain Name Servers (DNS). |
| `static_host_mapping` | map of objects | Host name for static address mapping. Key rule: Host-name must be alphanumeric and can contain hyphens. See the section below. |
| `time_zone` | string | Local time zone (default UTC). |

### `static_host_mapping.<key>`

| Attribute | Type | Description |
|---|---|---|
| `addresses` | set of string, required | IP Address. Rule: the VyOS format ip-address. |
| `aliases` | set of string | Alias for this address. Rule: invalid alias hostname, needs to be between 1 and 63 charactes. |
