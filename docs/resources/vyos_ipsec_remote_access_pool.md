---
page_title: "vyos_ipsec_remote_access_pool Resource"
subcategory: "VPN"
description: |-
  Configures the addresses and the DNS servers that remote IPsec users get.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_ipsec_remote_access_pool

Configures the addresses and the DNS servers that remote IPsec users get.

VyOS path: `vpn ipsec remote-access pool {name}`

## Example Usage

```hcl
resource "vyos_ipsec_remote_access_pool" "users" {
  name         = "USERS"
  prefix       = "10.0.220.0/24"
  name_servers = ["10.0.0.1"]
}
```

## Notes

- To change the name while a different resource uses it, set `lifecycle { create_before_destroy = true }`. OpenTofu then makes the new object first. Set it also before you remove the object together with the reference.

## Schema

### Required

- `name` (String) IP address pool for remote access users. A change replaces the resource.

### Optional

- `excludes` (Set of String) Local IPv4 or IPv6 pool prefix exclusions. Values: an IPv4 network, for example `192.0.2.0/24` or an IPv6 network, for example `2001:db8::/32`.
- `name_servers` (List of String) Domain Name Servers (DNS) addresses. Value: an IP address.
- `prefix` (String) Local IPv4 or IPv6 pool prefix. Values: an IPv4 network, for example `192.0.2.0/24` or an IPv6 network, for example `2001:db8::/32`.
- `range_start` (String) First IP address for local pool range.
- `range_stop` (String) Last IP address for local pool range.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_ipsec_remote_access_pool.users 'USERS'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_ipsec_remote_access_pool.users
  id = "USERS"
}
```

## Related documents

- [`vyos_ipsec_remote_access_connection`](vyos_ipsec_remote_access_connection.md)
- [Guide: Remote access VPN](../guides/remote-access-vpn.md)
