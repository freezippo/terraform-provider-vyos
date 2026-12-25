---
page_title: "vyos_show Data Source"
subcategory: "Other configuration"
description: |-
  Gives the output of any `show` command.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_show (Data Source)

Gives the output of any `show` command. Use it if there is no typed data source for the information.

> **Warning:** `output` is not sensitive. Do not read commands that show secrets, for example `show configuration`. Use `vyos_config` for the configuration.

## Example Usage

```hcl
check "vrrp" {
  data "vyos_show" "vrrp" {
    path     = ["vrrp"]
    wait_for = "LAN\\s+eth1\\s+10\\s+(MASTER|BACKUP)"
    timeout  = "30s"
  }

  assert {
    condition     = strcontains(data.vyos_show.vrrp.output, "MASTER")
    error_message = "This router is not the VRRP master."
  }
}
```

## Notes

- The output is a text for persons. A new VyOS version can change it. Examine your expression after each update.
- Some commands give JSON, for example `show ip ospf neighbor json`. Use `jsondecode` for them.
- Do not put an output with times or counters into a resource. The plan then always shows a change.

## Schema

### Required

- `path` (List of String) Words of the command without show, for example ["vrrp"] for show vrrp.

### Optional

- `timeout` (String) Time limit of wait\_for, for example 90s or 5m. After this time, the data source gives an error. Default: 60s.
- `wait_for` (String) Regular expression (RE2). The data source repeats the command until the output matches it.

### Read-Only

- `output` (String) Text that the command writes.

## Related documents

- [Guide: Solve problems with data sources](../guides/data-source-recipes.md)
