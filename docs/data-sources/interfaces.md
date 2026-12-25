---
page_title: "vyos_interfaces Data Source"
subcategory: "Interfaces"
description: |-
  Reads the current state of all interfaces, also the addresses from DHCP and PPPoE.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_interfaces (Data Source)

Reads the current state of all interfaces, also the addresses from DHCP and PPPoE.

## Example Usage

```hcl
# The internet provider gives the address of eth0 with DHCP.
data "vyos_interfaces" "current" {
  wait_for_address = ["eth0"]
  timeout          = "90s"
}

locals {
  wan_address = split("/", data.vyos_interfaces.current.interfaces["eth0"].addresses[0])[0]
}

output "wan_address" {
  value = local.wan_address
}

output "ports_without_link" {
  value = [for name, i in data.vyos_interfaces.current.interfaces : name if startswith(name, "eth") && i.enabled && !i.link_up]
}
```

## Notes

- The result contains all interfaces of the system, also interfaces that VyOS makes itself, for example `lo`.
- The result does not contain counters, because they change continuously. An output with a counter changes in each plan.

## Schema

### Optional

- `timeout` (String) Time limit of wait\_for\_address, for example 90s or 5m. After this time, the data source gives an error. Default: 60s.
- `wait_for_address` (Set of String) Names of interfaces, for example ["eth0"]. The data source waits until each of them has an address that is not link-local.

### Read-Only

- `interfaces` (Map of Object) State of the interfaces. The map key is the name, for example eth0. A VLAN has the name eth0.10. See the [nested schema](#nested--interfaces).

<a id="nested--interfaces"></a>
### Nested schema for `interfaces.<key>`

Read-Only:

- `addresses` (List of String) Addresses with the prefix length, for example 192.0.2.1/24. The IPv4 addresses are first.
- `description` (String) Description from the configuration.
- `enabled` (Boolean) The configuration does not disable the interface.
- `link_local_addresses` (List of String) IPv6 link-local addresses with the prefix length.
- `link_up` (Boolean) The interface is enabled and has a connection.
- `mac` (String) MAC address. Null for an interface without one, for example a tunnel.
- `master` (String) Name of the bridge, the bond or the VRF that contains the interface.
- `mtu` (Number) MTU.

## Related documents

- [`vyos_interface_ethernet`](../resources/interface_ethernet.md)
- [`vyos_interface_pppoe`](../resources/interface_pppoe.md)
- [Guide: Solve problems with data sources](../guides/data-source-recipes.md)
