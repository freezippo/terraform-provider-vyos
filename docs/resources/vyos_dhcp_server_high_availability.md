# vyos_dhcp_server_high_availability

<!-- cmd/gen makes this file. Do not change it. -->

DHCP high availability configuration.

VyOS path: `service dhcp-server high-availability`

## Import

```bash
tofu import vyos_dhcp_server_high_availability.example 'service dhcp-server high-availability'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `ca_certificate` | string | Certificate Authority in PKI configuration. |
| `certificate` | string | Certificate in PKI configuration. |
| `mode` | string | Configure high availability mode. Rule: Invalid DHCP high availability mode. VyOS default: `active-active`. |
| `name` | string, required | Peer name used to identify connection. Rule: Invalid failover peer name. May only contain letters, numbers and .-_. |
| `remote` | string, required | IPv4 remote address used for connection. |
| `source_address` | string, required | IPv4 source address used to initiate connection. |
| `status` | string, required | High availability hierarchy. Rule: Invalid DHCP high availability peer status. |
