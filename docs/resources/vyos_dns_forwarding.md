# vyos_dns_forwarding

<!-- cmd/gen makes this file. Do not change it. -->

DNS forwarding.

VyOS path: `service dns forwarding`

## Import

```bash
tofu import vyos_dns_forwarding.example 'service dns forwarding'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `allow_from` | set of string, required | Networks allowed to query this server. Rule: the VyOS format ip-prefix. |
| `authoritative_domain` | map of objects | Domain to host authoritative records for. See the section below. |
| `cache_size` | number | DNS forwarding cache size. Rule: the range 0 to 2147483647. VyOS default: `10000`. |
| `dhcp_interfaces` | set of string | Interfaces whose DHCP client nameservers to forward requests to. |
| `dns64_prefix` | string | Help to communicate between IPv6-only client and IPv4-only server. Rule: the VyOS format ipv6-prefix. |
| `dnssec` | string | DNSSEC mode. Rule: the pattern ^(?:(off\|process-no-validate\|process\|log-fail\|validate))$. VyOS default: `process-no-validate`. |
| `domain` | map of objects | Domain to forward to a custom DNS server. Key rule: the VyOS format fqdn. See the section below. |
| `exclude_throttle_addresses` | set of string | IP address or subnet. Rule: the VyOS format ipv4-address or the VyOS format ipv4-prefix or the VyOS format ipv6-address or the VyOS format ipv6-prefix. |
| `ignore_hosts_file` | bool | Do not use local /etc/hosts file in name resolution. |
| `listen_addresses` | set of string, required | Local IP addresses to listen on. |
| `name_server` | map of objects | Domain Name Servers (DNS) addresses to forward queries to. Key rule: the VyOS format ip-address. See the section below. |
| `negative_ttl` | number | Maximum amount of time negative entries are cached. Rule: the range 0 to 7200. VyOS default: `3600`. |
| `no_serve_rfc1918` | bool | Makes the server authoritatively not aware of RFC1918 addresses. |
| `options_ecs_add_for` | set of string | Client netmask for which EDNS Client Subnet will be added. |
| `options_ecs_ipv4_bits` | number | Number of bits of IPv4 address to pass for EDNS Client Subnet. Rule: the range 0 to 32. |
| `options_edns_subnet_allow_list` | set of string | Netmask or domain that we should enable EDNS subnet for. |
| `port` | number | Port number used by connection. Rule: Port number must be in range 1 to 65535. VyOS default: `53`. |
| `serve_stale_extension` | number | Number of times the expired TTL of a record is extended by 30 seconds when serving stale. Rule: the range 0 to 65535. VyOS default: `0`. |
| `source_addresses` | set of string | Source IP address used to initiate connection. Rule: the VyOS format ip-address. VyOS default: `0.0.0.0 ::`. |
| `system` | bool | Use system name servers. |
| `timeout` | number | Number of milliseconds to wait for a remote authoritative server to respond. Rule: the range 10 to 60000. VyOS default: `1500`. |

### `authoritative_domain.<key>`

| Attribute | Type | Description |
|---|---|---|
| `disable` | bool | Disable instance. |
| `records_a` | map of objects | A record. See the section below. |
| `records_aaaa` | map of objects | AAAA record. See the section below. |
| `records_cname` | map of objects | CNAME record. See the section below. |
| `records_mx` | map of objects | MX record. See the section below. |
| `records_ns` | map of objects | NS record. See the section below. |
| `records_ptr` | map of objects | PTR record. See the section below. |
| `records_spf` | map of objects | SPF record. See the section below. |
| `records_srv` | map of objects | SRV record. See the section below. |
| `records_txt` | map of objects | TXT record. See the section below. |

### `authoritative_domain.<key>.records_a.<key>`

| Attribute | Type | Description |
|---|---|---|
| `addresses` | set of string | IPv4 address. Rule: the VyOS format ipv4-address. |
| `disable` | bool | Disable instance. |
| `ttl` | number | Time-to-live (TTL). Rule: the range 0 to 2147483647. VyOS default: `300`. |

### `authoritative_domain.<key>.records_aaaa.<key>`

| Attribute | Type | Description |
|---|---|---|
| `addresses` | set of string | IPv6 address. Rule: the VyOS format ipv6-address. |
| `disable` | bool | Disable instance. |
| `ttl` | number | Time-to-live (TTL). Rule: the range 0 to 2147483647. VyOS default: `300`. |

### `authoritative_domain.<key>.records_cname.<key>`

| Attribute | Type | Description |
|---|---|---|
| `disable` | bool | Disable instance. |
| `target` | string | Target DNS name. |
| `ttl` | number | Time-to-live (TTL). Rule: the range 0 to 2147483647. VyOS default: `300`. |

### `authoritative_domain.<key>.records_mx.<key>`

| Attribute | Type | Description |
|---|---|---|
| `disable` | bool | Disable instance. |
| `server` | map of objects | Mail server. See the section below. |
| `ttl` | number | Time-to-live (TTL). Rule: the range 0 to 2147483647. VyOS default: `300`. |

### `authoritative_domain.<key>.records_mx.<key>.server.<key>`

| Attribute | Type | Description |
|---|---|---|
| `priority` | number | Server priority. Rule: the range 1 to 999. VyOS default: `10`. |

### `authoritative_domain.<key>.records_ns.<key>`

| Attribute | Type | Description |
|---|---|---|
| `disable` | bool | Disable instance. |
| `targets` | set of string | Target DNS server authoritative for subdomain. |
| `ttl` | number | Time-to-live (TTL). Rule: the range 0 to 2147483647. VyOS default: `300`. |

### `authoritative_domain.<key>.records_ptr.<key>`

| Attribute | Type | Description |
|---|---|---|
| `disable` | bool | Disable instance. |
| `target` | string | Target DNS name. |
| `ttl` | number | Time-to-live (TTL). Rule: the range 0 to 2147483647. VyOS default: `300`. |

### `authoritative_domain.<key>.records_spf.<key>`

| Attribute | Type | Description |
|---|---|---|
| `disable` | bool | Disable instance. |
| `ttl` | number | Time-to-live (TTL). Rule: the range 0 to 2147483647. VyOS default: `300`. |
| `value` | string | Record contents. |

### `authoritative_domain.<key>.records_srv.<key>`

| Attribute | Type | Description |
|---|---|---|
| `disable` | bool | Disable instance. |
| `entry` | map of objects | Service entry. Key rule: the range 0 to 65535. See the section below. |
| `ttl` | number | Time-to-live (TTL). Rule: the range 0 to 2147483647. VyOS default: `300`. |

### `authoritative_domain.<key>.records_srv.<key>.entry.<key>`

| Attribute | Type | Description |
|---|---|---|
| `hostname` | string | Server hostname. |
| `port` | number | Port number. Rule: the range 0 to 65536. |
| `priority` | number | Entry priority. Rule: the range 0 to 65535. VyOS default: `10`. |
| `weight` | number | Entry weight. Rule: the range 0 to 65535. VyOS default: `0`. |

### `authoritative_domain.<key>.records_txt.<key>`

| Attribute | Type | Description |
|---|---|---|
| `disable` | bool | Disable instance. |
| `ttl` | number | Time-to-live (TTL). Rule: the range 0 to 2147483647. VyOS default: `300`. |
| `values` | set of string | Record contents. |

### `domain.<key>`

| Attribute | Type | Description |
|---|---|---|
| `addnta` | bool | Add NTA (negative trust anchor) for this domain (must be set if the domain does not support DNSSEC). |
| `name_server` | map of objects, required | Domain Name Servers (DNS) addresses to forward queries to. Key rule: the VyOS format ip-address. See the section below. |
| `recursion_desired` | bool | Set the "recursion desired" bit in requests to the upstream nameserver. |

### `domain.<key>.name_server.<key>`

| Attribute | Type | Description |
|---|---|---|
| `port` | number | Port number used by connection. Rule: Port number must be in range 1 to 65535. VyOS default: `53`. |

### `name_server.<key>`

| Attribute | Type | Description |
|---|---|---|
| `port` | number | Port number used by connection. Rule: Port number must be in range 1 to 65535. VyOS default: `53`. |
