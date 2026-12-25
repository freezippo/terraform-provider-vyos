---
page_title: "Solve problems with data sources"
---

# Solve problems with data sources

Each section contains a problem and its solution. A data source only reads the router. For all data sources, see the [catalog](resources.md#data-sources).

| Problem | Solution |
|---|---|
| [The address of the WAN comes from DHCP](#the-address-of-the-wan-comes-from-dhcp) | `vyos_interfaces` with `wait_for_address` |
| [A fixed pause is too short or too long](#a-fixed-pause-is-too-short-or-too-long) | `wait_for_...` and `timeout` |
| [The apply is successful, but the VPN is down](#the-apply-is-successful-but-the-vpn-is-down) | `check` with `vyos_ipsec_status` |
| [A new router does not answer at once](#a-new-router-does-not-answer-at-once) | `vyos_system_info` with `timeout` |
| [The configuration fits only one VyOS version](#the-configuration-fits-only-one-vyos-version) | `vyos_system_info` with `postcondition` |
| [You need a list of versions and serial numbers](#you-need-a-list-of-versions-and-serial-numbers) | `vyos_system_info` with an output |
| [A different state manages a part of the router](#a-different-state-manages-a-part-of-the-router) | `vyos_config` |
| [A group must contain all ports of one type](#a-group-must-contain-all-ports-of-one-type) | `vyos_interfaces` with a filter |
| [Only one of two tunnels has traffic](#only-one-of-two-tunnels-has-traffic) | `vyos_routes` |
| [There is no data source for the information](#there-is-no-data-source-for-the-information) | `vyos_show` with a regular expression |
| [New servers need free addresses](#new-servers-need-free-addresses) | Numbers in a map, not a data source |
| [Each plan shows a change in an output](#each-plan-shows-a-change-in-an-output) | Select only stable values |
| [The drift detection always reports a change](#the-drift-detection-always-reports-a-change) | Put the data source outside of `check` |

## The address of the WAN comes from DHCP

**Problem.** A firewall of a cloud provider or a DNS record needs the public address of the router. The configuration contains only `addresses = ["dhcp"]`.

**Solution.** Read the state of the interface. `wait_for_address` waits until the DHCP server gives an address.

```hcl
resource "vyos_interface_ethernet" "wan" {
  name      = "eth0"
  addresses = ["dhcp"]
}

data "vyos_interfaces" "current" {
  wait_for_address = [vyos_interface_ethernet.wan.name]
  depends_on       = [vyos_interface_ethernet.wan]
}

output "wan_address" {
  value = split("/", data.vyos_interfaces.current.interfaces["eth0"].addresses[0])[0]
}
```

If the address changes, the next plan shows it. OpenTofu does not find the change between two plans. If the address changes frequently, use dynamic DNS on the router.

## A fixed pause is too short or too long

**Problem.** The next step needs a tunnel, a session or an address. `time_sleep` with 5 minutes always costs 5 minutes, and sometimes this is not sufficient.

**Solution.** Wait for the state. The data source continues immediately when the state is correct, and gives an error with the last state after `timeout`.

| State | Attribute |
|---|---|
| An interface has an address | `wait_for_address` in [`vyos_interfaces`](../data-sources/interfaces.md) |
| IKE and all tunnels of a peer are up | `wait_for_up` in [`vyos_ipsec_status`](../data-sources/ipsec_status.md) |
| A BGP session is established | `wait_for_established` in [`vyos_bgp_neighbors`](../data-sources/bgp_neighbors.md) |
| The router answers | `timeout` in [`vyos_system_info`](../data-sources/system_info.md) |
| Any output contains a text | `wait_for` in [`vyos_show`](../data-sources/show.md) |

## The apply is successful, but the VPN is down

**Problem.** VyOS accepts a configuration with an incorrect key or address. You find the fault only when a user calls.

**Solution.** Add a `check`. It shows a warning after the apply, but does not stop it.

```hcl
check "vpn" {
  data "vyos_ipsec_status" "current" {
    wait_for_up = ["site-b"]
    depends_on  = [vyos_ipsec_site_to_site_peer.site_b]
  }

  assert {
    condition     = data.vyos_ipsec_status.current.peers["site-b"].up
    error_message = "The VPN to site B is down."
  }
}
```

For the complete configuration with BGP, see [VPN and BGP with checks](vpn-with-checks.md).

## A new router does not answer at once

**Problem.** A different resource makes the virtual machine of the router. The first VyOS resource fails, because the API is not ready.

**Solution.** Wait for the router, and let the other resources depend on this data source.

```hcl
data "vyos_system_info" "ready" {
  timeout    = "5m"
  depends_on = [terraform_data.router_vm] # the resource that makes the virtual machine
}

resource "terraform_data" "router_vm" {}

resource "vyos_system" "main" {
  host_name  = "router-1"
  depends_on = [data.vyos_system_info.ready]
}
```

The image must already contain the API key and the address, and the `url` of the provider must be known during the plan.

## The configuration fits only one VyOS version

**Problem.** An older version does not know some attributes. The apply stops in the middle with an error of VyOS.

**Solution.** Examine the version during the plan, before the first change.

```hcl
data "vyos_system_info" "router" {
  lifecycle {
    postcondition {
      condition     = self.version == "2026.03"
      error_message = "We tested this configuration with VyOS 2026.03. The router has ${self.version}."
    }
  }
}
```

To accept all versions of the branch 1.5, compare `release_train` with `circinus`.

## You need a list of versions and serial numbers

**Problem.** You manage many routers, and you want to know which of them needs an update.

**Solution.** Give the data as an output. A script can read it with `tofu output -json inventory`.

```hcl
data "vyos_system_info" "router" {}

output "inventory" {
  value = {
    name    = data.vyos_system_info.router.host_name
    version = data.vyos_system_info.router.version
    model   = data.vyos_system_info.router.hardware_model
    serial  = data.vyos_system_info.router.serial_number
  }
}
```

## A different state manages a part of the router

**Problem.** A different team, or VyOS itself, manages some paths. You need the values, but you must not change them. If two states manage one path, each of them removes the changes of the other.

**Solution.** Read the path with `vyos_config`.

```hcl
data "vyos_config" "vlans" {
  path = ["interfaces", "ethernet", "eth1", "vif"]
}

locals {
  vlans = nonsensitive(jsondecode(data.vyos_config.vlans.config))
}

resource "vyos_firewall_interface_group" "vlans" {
  name       = "VLANS"
  interfaces = [for id in keys(local.vlans) : "eth1.${id}"]
}
```

- `config` is sensitive, because a configuration can contain keys. Use `nonsensitive` only if the path contains no secret.
- A node with many values gives a text if it has one value, and a list if it has more. `flatten([local.vlans["10"].address])` gives a list for the two.

## A group must contain all ports of one type

**Problem.** A person adds a port, but forgets to add it to the firewall group.

**Solution.** Select the interfaces by their description.

```hcl
data "vyos_interfaces" "current" {}

resource "vyos_firewall_interface_group" "lan" {
  name = "LAN"
  interfaces = [
    for name, i in data.vyos_interfaces.current.interfaces : name
    if startswith(coalesce(i.description, "-"), "LAN")
  ]
}
```

The data source reads the router before the apply. If the same configuration makes a new interface, add `depends_on` with the interface resources to the data source.

## Only one of two tunnels has traffic

**Problem.** Two tunnels must share the traffic (ECMP). If one of them has no route, all users still have a connection, and nobody sees the fault.

**Solution.** Count the active next hops of the best route.

```hcl
data "vyos_routes" "cloud" {
  prefix = "10.47.0.0/16"
}

check "ecmp" {
  assert {
    condition = length(flatten([
      for r in data.vyos_routes.cloud.routes : [for n in r.next_hops : n.interface if n.active] if r.selected
    ])) == 2
    error_message = "The traffic to the cloud does not use the two tunnels."
  }
}
```

## There is no data source for the information

**Problem.** You need a state that has no typed data source, for example VRRP or OSPF.

**Solution.** Run the `show` command and examine the text. Some commands give JSON, and `jsondecode` is then safer than a regular expression.

```hcl
check "ospf" {
  data "vyos_show" "ospf" {
    path = ["ip", "ospf", "neighbor", "json"]
  }

  assert {
    condition     = length(jsondecode(data.vyos_show.ospf.output)) > 0
    error_message = "The router has no OSPF neighbor."
  }
}
```

For an example with a regular expression, see [`vyos_show`](../data-sources/show.md).

## New servers need free addresses

**Problem.** You want to give the next free address to a new server. A data source that searches for a free address finds a different address in each plan, because the first address is then in use. OpenTofu would move the server again and again.

**Solution.** Do not search. Give each server a fixed number in the configuration, and calculate the address from it. A second server with the same number gives an error in the plan.

```hcl
locals {
  servers = {
    web = { number = 20, mac = "02:00:00:00:00:20" }
    db  = { number = 21, mac = "02:00:00:00:00:21" }
  }
}

resource "vyos_dhcp_server_network" "servers" {
  name = "SERVERS"
  subnet = {
    "10.0.20.0/24" = {
      subnet_id = 20
      range     = { main = { start = "10.0.20.100", stop = "10.0.20.199" } }
      static_mapping = {
        for name, s in local.servers : name => { mac = s.mac, ip_address = cidrhost("10.0.20.0/24", s.number) }
      }
    }
  }

  lifecycle {
    precondition {
      condition     = length(distinct([for s in local.servers : s.number])) == length(local.servers)
      error_message = "Two servers have the same number."
    }
  }
}
```

## Each plan shows a change in an output

**Problem.** An output contains a counter, a time or a number of prefixes. OpenTofu then shows a change in each plan, and you do not see the important changes.

**Solution.** Put only stable values in an output. For this reason, the typed data sources give no uptime and no counters. Compare a number in a `check`, and not in an output:

```hcl
check "prefixes" {
  data "vyos_bgp_neighbors" "current" {}

  assert {
    condition = alltrue([
      for address, n in data.vyos_bgp_neighbors.current.neighbors : n.established
    ])
    error_message = "One or more BGP sessions are down."
  }
}
```

## The drift detection always reports a change

**Problem.** A CI job runs `tofu plan -detailed-exitcode` to find changes on the router. After you add a `check` with a data source inside, the exit code is always 2, also if there is no change. OpenTofu always reads such a data source again during the apply, and counts this as a change of the plan.

**Solution.** Select one of these two:

- Exclude the data source in the CI job: `tofu plan -detailed-exitcode -exclude=data.vyos_ipsec_status.current`.
- Put the data source outside of the `check`, and do not wait. The plan is then empty, and the assertion still gives only a warning:

```hcl
data "vyos_ipsec_status" "current" {}

check "vpn" {
  assert {
    condition     = try(data.vyos_ipsec_status.current.peers["site-b"].up, false)
    error_message = "The VPN to site B is down."
  }
}
```

| Position of the data source | Waits | If the VPN is down | Plan without a change |
|---|---|---|---|
| Inside `check`, with `wait_for_up` | Yes | Warning | Exit code 2 |
| Outside `check`, without `wait_for_up` | No | Warning | Exit code 0 |
| Outside `check`, with `wait_for_up` | Yes | Error | Exit code 0 |

## Rules for all data sources

- OpenTofu reads a data source during the plan. If it has `depends_on` with a resource that changes, OpenTofu reads it during the apply, after the change.
- Inside a `check`, an error of the data source is a warning. Outside, it stops the plan or the apply.
- The data sources ignore fields that they do not know. A new VyOS version can thus add a field, and you get no error and no warning.
