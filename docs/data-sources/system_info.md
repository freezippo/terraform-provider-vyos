---
page_title: "vyos_system_info Data Source"
subcategory: "System"
description: |-
  Reads the version, the host name and the hardware of the router.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_system_info (Data Source)

Reads the version, the host name and the hardware of the router.

## Example Usage

```hcl
data "vyos_system_info" "router" {
  timeout = "5m" # a new router can still start

  lifecycle {
    postcondition {
      condition     = self.release_train == "circinus"
      error_message = "This configuration is for VyOS 1.5, and the router has ${self.version}."
    }
  }
}

output "inventory" {
  value = {
    name    = data.vyos_system_info.router.host_name
    version = data.vyos_system_info.router.version
    model   = data.vyos_system_info.router.hardware_model
    serial  = data.vyos_system_info.router.serial_number
  }
}
```

## Notes

- With `timeout`, the data source waits until a new or restarted router answers. An incorrect API key or certificate gives an error immediately.
- The `url` of the provider must be known during the plan. Thus the first apply cannot make a virtual machine with a random address and configure it.

## Schema

### Optional

- `timeout` (String) Wait until the router answers, with this time limit, for example 5m. Without this attribute, the data source does not wait.

### Read-Only

- `architecture` (String) Architecture, for example x86\_64.
- `hardware_model` (String) Model of the hardware.
- `hardware_uuid` (String) UUID of the hardware.
- `hardware_vendor` (String) Manufacturer of the hardware.
- `host_name` (String) Host name.
- `release_train` (String) Name of the VyOS branch. The name of VyOS 1.5 is circinus.
- `serial_number` (String) Serial number of the hardware. Many virtual machines have none, and the value is then null.
- `system_type` (String) Physical or virtual system, for example KVM guest.
- `version` (String) VyOS version, for example 2026.03.

## Related documents

- [`vyos_system`](../resources/system.md)
- [Guide: Solve problems with data sources](../guides/data-source-recipes.md)
