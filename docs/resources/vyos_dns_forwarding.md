---
page_title: "vyos_dns_forwarding Resource"
subcategory: "Services"
description: |-
  Configures a DNS resolver with a cache for the clients.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_dns_forwarding

Configures a DNS resolver with a cache for the clients. It can send some domains to different servers, and can answer for its own domains.

VyOS path: `service dns forwarding`

> **Warning:** Permit only your own networks in `allow_from`. An open resolver on the internet is used for attacks.

## Example Usage

```hcl
resource "vyos_dns_forwarding" "main" {
  listen_addresses = ["10.0.0.1"]
  allow_from       = ["10.0.0.0/16"]
  cache_size       = 10000
  name_server      = { "9.9.9.9" = {}, "149.112.112.112" = {} }

  # Send the questions about the internal domain to a different server.
  domain = {
    "corp.example.com" = { name_server = { "10.0.0.53" = {} }, recursion_desired = true }
  }

  # Records that this router knows.
  authoritative_domain = {
    "lab.example.com" = {
      records_a     = { nas = { addresses = ["10.0.0.40"] } }
      records_cname = { files = { target = "nas.lab.example.com." } }
    }
  }
}
```

## Dependencies

VyOS needs these items first. Refer to them, or write `depends_on`:

- An interface with the listen address

## Notes

- A router has only one resource of this type.

## Schema

### Required

- `allow_from` (Set of String) Networks allowed to query this server. Value: a network, for example `192.0.2.0/24`.
- `listen_addresses` (Set of String) Local IP addresses to listen on.

### Optional

- `authoritative_domain` (Map of Object) Domain to host authoritative records for. See the [nested schema](#nested--authoritative_domain).
- `cache_size` (Number) DNS forwarding cache size. Value: 0 to 2147483647. VyOS default: `10000`.
- `dhcp_interfaces` (Set of String) Interfaces whose DHCP client nameservers to forward requests to.
- `dns64_prefix` (String) Help to communicate between IPv6-only client and IPv4-only server. Value: an IPv6 network, for example `2001:db8::/32`.
- `dnssec` (String) DNSSEC mode. Values: `off`, `process-no-validate`, `process`, `log-fail` or `validate`. VyOS default: `process-no-validate`.
- `domain` (Map of Object) Domain to forward to a custom DNS server. Map key: a domain name. See the [nested schema](#nested--domain).
- `exclude_throttle_addresses` (Set of String) IP address or subnet. Values: an IPv4 address, an IPv4 network, for example `192.0.2.0/24`, an IPv6 address or an IPv6 network, for example `2001:db8::/32`.
- `ignore_hosts_file` (Boolean) Do not use local /etc/hosts file in name resolution.
- `name_server` (Map of Object) Domain Name Servers (DNS) addresses to forward queries to. Map key: an IP address. See the [nested schema](#nested--name_server).
- `negative_ttl` (Number) Maximum amount of time negative entries are cached. Value: 0 to 7200. VyOS default: `3600`.
- `no_serve_rfc1918` (Boolean) Makes the server authoritatively not aware of RFC1918 addresses.
- `options_ecs_add_for` (Set of String) Client netmask for which EDNS Client Subnet will be added.
- `options_ecs_ipv4_bits` (Number) Number of bits of IPv4 address to pass for EDNS Client Subnet. Value: 0 to 32.
- `options_edns_subnet_allow_list` (Set of String) Netmask or domain that we should enable EDNS subnet for.
- `port` (Number) Port number used by connection. Value: 1 to 65535. VyOS default: `53`.
- `serve_stale_extension` (Number) Number of times the expired TTL of a record is extended by 30 seconds when serving stale. Value: 0 to 65535. VyOS default: `0`.
- `source_addresses` (Set of String) Source IP address used to initiate connection. Value: an IP address. VyOS default: `0.0.0.0 ::`.
- `system` (Boolean) Use system name servers.
- `timeout` (Number) Number of milliseconds to wait for a remote authoritative server to respond. Value: 10 to 60000. VyOS default: `1500`.

<a id="nested--authoritative_domain"></a>
### Nested schema for `authoritative_domain.<key>`

Optional:

- `disable` (Boolean) Disable instance.
- `records_a` (Map of Object) A record. See the [nested schema](#nested--authoritative_domain--records_a).
- `records_aaaa` (Map of Object) AAAA record. See the [nested schema](#nested--authoritative_domain--records_aaaa).
- `records_cname` (Map of Object) CNAME record. See the [nested schema](#nested--authoritative_domain--records_cname).
- `records_mx` (Map of Object) MX record. See the [nested schema](#nested--authoritative_domain--records_mx).
- `records_ns` (Map of Object) NS record. See the [nested schema](#nested--authoritative_domain--records_ns).
- `records_ptr` (Map of Object) PTR record. See the [nested schema](#nested--authoritative_domain--records_ptr).
- `records_spf` (Map of Object) SPF record. See the [nested schema](#nested--authoritative_domain--records_spf).
- `records_srv` (Map of Object) SRV record. See the [nested schema](#nested--authoritative_domain--records_srv).
- `records_txt` (Map of Object) TXT record. See the [nested schema](#nested--authoritative_domain--records_txt).

<a id="nested--authoritative_domain--records_a"></a>
### Nested schema for `authoritative_domain.<key>.records_a.<key>`

Optional:

- `addresses` (Set of String) IPv4 address. Value: an IPv4 address.
- `disable` (Boolean) Disable instance.
- `ttl` (Number) Time-to-live (TTL). Value: 0 to 2147483647. VyOS default: `300`.

<a id="nested--authoritative_domain--records_aaaa"></a>
### Nested schema for `authoritative_domain.<key>.records_aaaa.<key>`

Optional:

- `addresses` (Set of String) IPv6 address. Value: an IPv6 address.
- `disable` (Boolean) Disable instance.
- `ttl` (Number) Time-to-live (TTL). Value: 0 to 2147483647. VyOS default: `300`.

<a id="nested--authoritative_domain--records_cname"></a>
### Nested schema for `authoritative_domain.<key>.records_cname.<key>`

Optional:

- `disable` (Boolean) Disable instance.
- `target` (String) Target DNS name.
- `ttl` (Number) Time-to-live (TTL). Value: 0 to 2147483647. VyOS default: `300`.

<a id="nested--authoritative_domain--records_mx"></a>
### Nested schema for `authoritative_domain.<key>.records_mx.<key>`

Optional:

- `disable` (Boolean) Disable instance.
- `server` (Map of Object) Mail server. See the [nested schema](#nested--authoritative_domain--records_mx--server).
- `ttl` (Number) Time-to-live (TTL). Value: 0 to 2147483647. VyOS default: `300`.

<a id="nested--authoritative_domain--records_mx--server"></a>
### Nested schema for `authoritative_domain.<key>.records_mx.<key>.server.<key>`

Optional:

- `priority` (Number) Server priority. Value: 1 to 999. VyOS default: `10`.

<a id="nested--authoritative_domain--records_ns"></a>
### Nested schema for `authoritative_domain.<key>.records_ns.<key>`

Optional:

- `disable` (Boolean) Disable instance.
- `targets` (Set of String) Target DNS server authoritative for subdomain.
- `ttl` (Number) Time-to-live (TTL). Value: 0 to 2147483647. VyOS default: `300`.

<a id="nested--authoritative_domain--records_ptr"></a>
### Nested schema for `authoritative_domain.<key>.records_ptr.<key>`

Optional:

- `disable` (Boolean) Disable instance.
- `target` (String) Target DNS name.
- `ttl` (Number) Time-to-live (TTL). Value: 0 to 2147483647. VyOS default: `300`.

<a id="nested--authoritative_domain--records_spf"></a>
### Nested schema for `authoritative_domain.<key>.records_spf.<key>`

Optional:

- `disable` (Boolean) Disable instance.
- `ttl` (Number) Time-to-live (TTL). Value: 0 to 2147483647. VyOS default: `300`.
- `value` (String) Record contents.

<a id="nested--authoritative_domain--records_srv"></a>
### Nested schema for `authoritative_domain.<key>.records_srv.<key>`

Optional:

- `disable` (Boolean) Disable instance.
- `entry` (Map of Object) Service entry. Map key: 0 to 65535. See the [nested schema](#nested--authoritative_domain--records_srv--entry).
- `ttl` (Number) Time-to-live (TTL). Value: 0 to 2147483647. VyOS default: `300`.

<a id="nested--authoritative_domain--records_srv--entry"></a>
### Nested schema for `authoritative_domain.<key>.records_srv.<key>.entry.<key>`

Optional:

- `hostname` (String) Server hostname.
- `port` (Number) Port number. Value: 0 to 65536.
- `priority` (Number) Entry priority. Value: 0 to 65535. VyOS default: `10`.
- `weight` (Number) Entry weight. Value: 0 to 65535. VyOS default: `0`.

<a id="nested--authoritative_domain--records_txt"></a>
### Nested schema for `authoritative_domain.<key>.records_txt.<key>`

Optional:

- `disable` (Boolean) Disable instance.
- `ttl` (Number) Time-to-live (TTL). Value: 0 to 2147483647. VyOS default: `300`.
- `values` (Set of String) Record contents.

<a id="nested--domain"></a>
### Nested schema for `domain.<key>`

Required:

- `name_server` (Map of Object) Domain Name Servers (DNS) addresses to forward queries to. Map key: an IP address. See the [nested schema](#nested--domain--name_server).

Optional:

- `addnta` (Boolean) Add NTA (negative trust anchor) for this domain (must be set if the domain does not support DNSSEC).
- `recursion_desired` (Boolean) Set the "recursion desired" bit in requests to the upstream nameserver.

<a id="nested--domain--name_server"></a>
### Nested schema for `domain.<key>.name_server.<key>`

Optional:

- `port` (Number) Port number used by connection. Value: 1 to 65535. VyOS default: `53`.

<a id="nested--name_server"></a>
### Nested schema for `name_server.<key>`

Optional:

- `port` (Number) Port number used by connection. Value: 1 to 65535. VyOS default: `53`.

## Import

The ID is always `service dns forwarding`.

```bash
tofu import vyos_dns_forwarding.main 'service dns forwarding'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_dns_forwarding.main
  id = "service dns forwarding"
}
```

## Related documents

- [`vyos_dhcp_server_network`](vyos_dhcp_server_network.md)
- [`vyos_system`](vyos_system.md)
- [Guide: Internet gateway](../guides/internet-gateway.md)
