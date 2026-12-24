# vyos_ipsec_remote_access_pool

<!-- cmd/gen makes this file. Do not change it. -->

IP address pool for remote access users.

VyOS path: `vpn ipsec remote-access pool {name}`

## Import

```bash
tofu import vyos_ipsec_remote_access_pool.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | IP address pool for remote access users. A change replaces the resource. |
| `excludes` | set of string | Local IPv4 or IPv6 pool prefix exclusions. Rule: the VyOS format ipv4-prefix or the VyOS format ipv6-prefix. |
| `name_servers` | list of string | Domain Name Servers (DNS) addresses. Rule: the VyOS format ip-address. |
| `prefix` | string | Local IPv4 or IPv6 pool prefix. Rule: the VyOS format ipv4-prefix or the VyOS format ipv6-prefix. |
| `range_start` | string | First IP address for local pool range. |
| `range_stop` | string | Last IP address for local pool range. |
