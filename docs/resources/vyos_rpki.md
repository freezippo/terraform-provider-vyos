# vyos_rpki

<!-- cmd/gen makes this file. Do not change it. -->

Resource Public Key Infrastructure (RPKI).

VyOS path: `protocols rpki`

## Import

```bash
tofu import vyos_rpki.example 'protocols rpki'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `cache` | map of objects, required | RPKI cache server address. Key rule: the VyOS format ip-address or the VyOS format fqdn. See the section below. |
| `expire_interval` | number | Interval to wait before expiring the cache. Rule: the range 600 to 172800. VyOS default: `7200`. |
| `polling_period` | number | Cache polling interval. Rule: the range 1 to 86400. VyOS default: `300`. |
| `retry_interval` | number | Retry interval to connect to the cache server. Rule: the range 1 to 7200. VyOS default: `600`. |

### `cache.<key>`

| Attribute | Type | Description |
|---|---|---|
| `port` | number, required | Port number used by connection. Rule: Port number must be in range 1 to 65535. |
| `preference` | number, required | Preference of the cache server. Rule: the range 1 to 255. |
| `source_address` | string | IPv4 address used to initiate connection. |
| `ssh_key` | string | OpenSSH key in PKI configuration. |
| `ssh_username` | string | Username used for authentication. Rule: Username is limited to ASCII characters only, with a total length of 128. |
