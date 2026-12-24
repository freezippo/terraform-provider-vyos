---
page_title: "vyos_ntp Resource"
subcategory: "Services"
description: |-
  Configures the time servers of the router, and can also give the time to clients.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_ntp

Configures the time servers of the router, and can also give the time to clients.

VyOS path: `service ntp`

## Example Usage

```hcl
resource "vyos_ntp" "main" {
  server = {
    "ptbtime1.ptb.de" = { nts = true, prefer = true }
    "pool.ntp.org"    = { pool = true }
  }
  allow_clients    = ["10.0.0.0/16"]
  listen_addresses = ["10.0.0.1"]
}
```

## Notes

- A router has only one resource of this type.
- A new VyOS installation contains this service. Import it first.
- Without `allow_clients`, the router does not answer the clients.

## Schema

### Required

- `server` (Map of Object) Network Time Protocol (NTP) server. Map key: an IP address or a domain name. See the [nested schema](#nested--server).

### Optional

- `allow_clients` (Set of String) Allowed IP client addresses.
- `interface` (String) Interface to use.
- `leap_second` (String) Leap second behavior. Values: `ignore`, `smear`, `system` or `timezone`. VyOS default: `timezone`.
- `listen_addresses` (Set of String) Local IP addresses to listen on.
- `vrf` (String) VRF instance name. Value: a VRF name.

<a id="nested--server"></a>
### Nested schema for `server.<key>`

Optional:

- `noselect` (Boolean) Marks the server as unused.
- `nts` (Boolean) Enable Network Time Security (NTS) for the server.
- `pool` (Boolean) Associate with a number of remote servers.
- `prefer` (Boolean) Marks the server as preferred.

## Import

The ID is always `service ntp`.

```bash
tofu import vyos_ntp.main 'service ntp'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_ntp.main
  id = "service ntp"
}
```

## Related documents

- [`vyos_system`](vyos_system.md)
