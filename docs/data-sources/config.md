---
page_title: "vyos_config Data Source"
subcategory: "Other configuration"
description: |-
  Reads the configuration below any VyOS path.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_config (Data Source)

Reads the configuration below any VyOS path. Use it for a part of the router that a different state, a person or VyOS itself manages.

> **Warning:** The result can contain passwords and keys. OpenTofu does not show it, but it is in the state as plain text. Read the longest possible path, and use [state encryption](https://opentofu.org/docs/language/state/encryption/).

## Example Usage

```hcl
# A different team manages the VLANs of this router. Read them, but do not change them.
data "vyos_config" "vlans" {
  path = ["interfaces", "ethernet", "eth1", "vif"]
}

locals {
  # The result is sensitive, because a configuration can contain secrets. VLAN numbers are not secret.
  vlans = nonsensitive(jsondecode(data.vyos_config.vlans.config))
}

resource "vyos_firewall_interface_group" "vlans" {
  name       = "VLANS"
  interfaces = data.vyos_config.vlans.exists ? [for id in keys(local.vlans) : "eth1.${id}"] : ["eth1"]
}
```

## Notes

- Read `exists` first. A path that does not exist gives no error, and `config` is `{}`.
- `config` is sensitive. OpenTofu then does not accept it in `for_each` and in a usual output. If the data contains no secret, use `nonsensitive(...)`.
- If your configuration manages the path, use the attributes of the resource instead, for example `vyos_interface_ethernet.wan.addresses`.

## Schema

### Required

- `path` (List of String) VyOS path, for example ["interfaces", "ethernet", "eth0"].

### Read-Only

- `config` (String, Sensitive) Configuration below the path, as JSON. Use jsondecode. All values are texts. A node without a value, and a path that does not exist, give {}. A node that can have many values gives a text if it has one value, and a list if it has more.
- `exists` (Boolean) The router has this path.

## Related documents

- [`vyos_config`](../resources/config.md)
- [Guide: Solve problems with data sources](../guides/data-source-recipes.md)
- [Guide: Import an existing router](../guides/import-existing-router.md)
