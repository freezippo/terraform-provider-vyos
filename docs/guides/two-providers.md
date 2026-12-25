---
page_title: "Two internet providers"
---

# Two internet providers

This guide uses two internet providers without BGP:

- The default route uses provider 1. If provider 1 has a fault, VyOS changes to provider 2.
- The guest network always uses provider 2.
- The router answers a connection through the provider on which it arrived.

## Which method to use

| Goal | Resource |
|---|---|
| One provider, the other is a reserve | [`vyos_failover_route`](../resources/failover_route.md) (this guide) |
| Some networks or protocols use a fixed provider | [`vyos_policy_route`](../resources/policy_route.md) and [`vyos_static_table`](../resources/static_table.md) (this guide) |
| The connections use the two providers at the same time | [`vyos_wan_load_balancing`](../resources/wan_load_balancing.md) |
| Your own public prefix | [BGP](bgp-edge.md) |

Do not use `vyos_wan_load_balancing` together with a policy route for the same traffic. The two change the routing table with marks.

## Before you start

The interfaces `eth0` and `eth2` must have the addresses in `locals`. Remove a static default route that exists, or give it a larger distance.

> **Warning:** This configuration changes the default route. If your computer reaches the router through the internet, read [Safe changes](safe-changes.md).

## Configuration

<!-- file: examples/guides/two-providers/main.tf -->
```hcl
terraform {
  required_providers {
    vyos = { source = "freezippo/vyos" }
  }
}

provider "vyos" {
  url          = "https://10.0.0.1"
  ca_cert_file = "router-ca.pem"
}

locals {
  isp1 = { interface = "eth0", address = "203.0.113.2", gateway = "203.0.113.1", target = "192.0.2.1" }
  isp2 = { interface = "eth2", address = "198.51.100.2", gateway = "198.51.100.1", target = "192.0.2.2" }
}

# The default route uses provider 1. If its target does not reply, provider 2 is used.
resource "vyos_failover_route" "default" {
  prefix = "0.0.0.0/0"
  next_hops = {
    (local.isp1.gateway) = {
      interface     = local.isp1.interface
      metric        = 10
      check_type    = "icmp"
      check_targets = { (local.isp1.target) = {} }
    }
    (local.isp2.gateway) = {
      interface     = local.isp2.interface
      metric        = 20
      check_type    = "icmp"
      check_targets = { (local.isp2.target) = {} }
    }
  }
}

# Each check must go through the correct provider.
resource "vyos_static_route" "check1" {
  prefix   = "${local.isp1.target}/32"
  next_hop = { (local.isp1.gateway) = {} }
}

resource "vyos_static_route" "check2" {
  prefix   = "${local.isp2.target}/32"
  next_hop = { (local.isp2.gateway) = {} }
}

# One routing table for each provider.
resource "vyos_static_table" "isp1" {
  table  = 101
  routes = { "0.0.0.0/0" = { next_hop = { (local.isp1.gateway) = {} } } }
}

resource "vyos_static_table" "isp2" {
  table  = 102
  routes = { "0.0.0.0/0" = { next_hop = { (local.isp2.gateway) = {} } } }
}

# The router sends its own replies through the provider that owns the address.
resource "vyos_policy_local_route" "main" {
  rules = {
    10 = { source_addresses = [local.isp1.address], set_table = vyos_static_table.isp1.table }
    20 = { source_addresses = [local.isp2.address], set_table = vyos_static_table.isp2.table }
  }
}

# The guests always use provider 2.
resource "vyos_policy_route" "guests" {
  name       = "GUESTS"
  interfaces = ["eth1.20"]
  rules = {
    10 = { destination_address = "10.0.0.0/8", set_table = "main" }
    20 = { source_address = "10.0.20.0/24", set_table = vyos_static_table.isp2.table }
  }
}

resource "vyos_nat_source_rule" "isp1" {
  rule                    = 100
  outbound_interface_name = local.isp1.interface
  source_address          = "10.0.0.0/8"
  translation_address     = local.isp1.address
}

resource "vyos_nat_source_rule" "isp2" {
  rule                    = 110
  outbound_interface_name = local.isp2.interface
  source_address          = "10.0.0.0/8"
  translation_address     = local.isp2.address
}
```

## How it operates

- The check uses a target behind the provider, not the gateway. A fault in the network of the provider is then also visible. Use targets that always reply, and a different target for each provider.
- The routes `check1` and `check2` send each check through its own provider. Without them, the check of provider 1 can go through provider 2 and give an incorrect result.
- Rule 10 in the policy route keeps the internal traffic in the table `main`. The table `102` has only a default route, and does not know your internal networks.
- Each provider has its own source NAT rule, because the public address is different.
- After a change of the provider, the existing connections stop, because their public address changes.

## Examine the result

```text
show ip route
show ip route table 102
show policy route
```
