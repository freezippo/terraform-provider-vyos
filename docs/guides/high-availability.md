---
page_title: "High availability"
---

# High availability

This guide joins two routers. If one router stops, the other router continues in some seconds:

- VRRP moves the addresses `10.0.0.1` and `203.0.113.4`.
- The connection table is on the two routers, thus the connections of the users continue.
- The two DHCP servers know the same leases.

```text
              203.0.113.4 (virtual)
        .2 /                          \ .3
   [ router 1 ] == eth2, 10.0.254.0/29 == [ router 2 ]
        .2 \                          / .3
                10.0.0.1 (virtual)
```

## One configuration for two routers

The two routers have almost the same configuration. This guide uses one file, and the variable `role` selects the differences. Each router has its own state. A workspace is an easy method:

```bash
tofu workspace new primary
tofu apply -var role=primary

tofu workspace new secondary
tofu apply -var role=secondary
```

For the subsequent changes, use `tofu workspace select primary` first. Change the secondary router first, examine it, and then change the primary router.

> **Warning:** Do not apply `role=secondary` in the workspace `primary`. OpenTofu then changes the other router with an incorrect state. In a pipeline, set the two values together.

## Before you start

- The network must permit VRRP (IP protocol 112). In a virtual environment, the switch must permit the MAC addresses and gratuitous ARP. This guide uses unicast (`peer_addresses`).
- If the input chain has `default_action = "drop"`, accept the protocol `vrrp`, all traffic from `10.0.254.0/29` on `eth2`, and the HTTPS API.
- Import the Ethernet interfaces, because VyOS makes them itself.
- The provider connects to the address of the router itself (`10.0.0.2` or `10.0.0.3`), not to the virtual address.

## Configuration

<!-- file: examples/guides/high-availability/main.tf -->
```hcl
terraform {
  required_providers {
    vyos = { source = "freezippo/vyos" }
  }
}

variable "role" {
  description = "Role of this router: primary or secondary"
  type        = string
  validation {
    condition     = contains(["primary", "secondary"], var.role)
    error_message = "The role must be primary or secondary."
  }
}

locals {
  primary = var.role == "primary"
  # The last number of the addresses of this router and of the other router.
  me   = local.primary ? 2 : 3
  peer = local.primary ? 3 : 2
}

provider "vyos" {
  url          = "https://10.0.0.${local.me}"
  ca_cert_file = "router-ca.pem"
}

# Each router has its own addresses. The virtual addresses are in the VRRP groups.

resource "vyos_interface_ethernet" "wan" {
  name      = "eth0"
  addresses = ["203.0.113.${local.me}/24"]
}

resource "vyos_interface_ethernet" "lan" {
  name      = "eth1"
  addresses = ["10.0.0.${local.me}/24"]
}

resource "vyos_interface_ethernet" "sync" {
  name        = "eth2"
  description = "Direct link to the other router"
  addresses   = ["10.0.254.${local.me}/29"]
}

# VRRP

resource "vyos_vrrp_group" "wan" {
  name           = "WAN"
  interface      = vyos_interface_ethernet.wan.name
  vrid           = 20
  priority       = local.primary ? 200 : 100
  addresses      = { "203.0.113.4/24" = {} }
  peer_addresses = ["203.0.113.${local.peer}"]
}

resource "vyos_vrrp_group" "lan" {
  name           = "LAN"
  interface      = vyos_interface_ethernet.lan.name
  vrid           = 10
  priority       = local.primary ? 200 : 100
  addresses      = { "10.0.0.1/24" = {} }
  peer_addresses = ["10.0.0.${local.peer}"]
}

resource "vyos_vrrp_sync_group" "main" {
  name    = "MAIN"
  members = [vyos_vrrp_group.wan.name, vyos_vrrp_group.lan.name]
}

# The connections continue on the other router.

resource "vyos_conntrack_sync" "main" {
  failover_mechanism_vrrp_sync_group = vyos_vrrp_sync_group.main.name
  interfaces                         = { (vyos_interface_ethernet.sync.name) = { peer = "10.0.254.${local.peer}" } }
  accept_protocols                   = ["tcp", "udp", "icmp"]
  ignore_addresses                   = ["10.0.0.1", "10.0.0.2", "10.0.0.3", "203.0.113.2", "203.0.113.3", "203.0.113.4"]
}

# NAT uses the virtual address. Thus the connections do not change with the router.

resource "vyos_nat_source_rule" "internet" {
  rule                    = 100
  outbound_interface_name = vyos_interface_ethernet.wan.name
  source_address          = "10.0.0.0/24"
  translation_address     = "203.0.113.4"
}

# DHCP

resource "vyos_dhcp_server_network" "lan" {
  name = "LAN"
  subnet = {
    "10.0.0.0/24" = {
      subnet_id             = 1
      option_default_router = "10.0.0.1"
      option_name_servers   = ["9.9.9.9"]
      range                 = { main = { start = "10.0.0.100", stop = "10.0.0.199" } }
    }
  }
  depends_on = [vyos_interface_ethernet.lan]
}

resource "vyos_dhcp_server_high_availability" "main" {
  name           = "LAN"
  status         = var.role
  mode           = "active-passive"
  source_address = "10.0.254.${local.me}"
  remote         = "10.0.254.${local.peer}"
  depends_on     = [vyos_dhcp_server_network.lan, vyos_interface_ethernet.sync]
}
```

## How it operates

- The sync group keeps the two virtual addresses on the same router. Without it, a fault of only one port sends the traffic to a router that has no other side.
- The source NAT uses the virtual address. If it used `masquerade`, the public address would change with the router and the connections would stop.
- The clients use `10.0.0.1` as the gateway. The DHCP servers talk to each other through the direct link.

The provider tests of `vyos_conntrack_sync` and `vyos_dhcp_server_high_availability` used one router. Test the change between your two routers before you use this configuration in production.

## Examine the result

```text
show vrrp
show conntrack-sync status
show dhcp server leases
```

For a test, start a long download, then restart the primary router. The download must continue.

## Keep the configurations equal

In this guide, OpenTofu writes the firewall and the NAT to the two routers. This is the recommended method. [`vyos_config_sync`](../resources/config_sync.md) is a different method: the primary router sends the sections itself. Do not use the two methods for the same sections.
