---
page_title: "Zone firewall"
---

# Zone firewall

A zone firewall groups the interfaces into zones. A ruleset controls each direction between two zones. This guide uses four zones:

| From \ To | WAN | LAN | DMZ | LOCAL (the router) |
|---|---|---|---|---|
| **WAN** | | replies | HTTP, HTTPS | replies |
| **LAN** | all | | HTTP, HTTPS | SSH, API, DNS, DHCP, ping |
| **DMZ** | all | replies | | replies |
| **LOCAL** | all | all | all | |

## Before you start

> **Warning:** A zone with `local_zone = true` controls all traffic to and from the router. If the direction from `LOCAL` to `LAN`, or from `LAN` to `LOCAL`, has no applicable ruleset, you lose the access. Read [Safe changes](safe-changes.md).

Your computer must be in the zone `LAN` in this example. The interfaces `eth0`, `eth1` and `eth2` must exist.

## Configuration

<!-- file: examples/guides/zone-firewall/main.tf -->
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
  replies = { action = "accept", states = ["established", "related"] }
}

resource "vyos_firewall_ipv4_ruleset" "replies" {
  name           = "REPLIES"
  description    = "Only replies"
  default_action = "drop"
  rules          = { 10 = local.replies }
}

resource "vyos_firewall_ipv4_ruleset" "all" {
  name           = "ALL"
  default_action = "accept"
}

resource "vyos_firewall_ipv4_ruleset" "to_dmz" {
  name           = "TO-DMZ"
  description    = "The web servers in the DMZ"
  default_action = "drop"
  rules = {
    10 = local.replies
    20 = { action = "accept", protocol = "tcp", destination_port = "80,443" }
  }
}

resource "vyos_firewall_ipv4_ruleset" "lan_to_router" {
  name           = "LAN-TO-ROUTER"
  description    = "SSH, HTTPS API, DNS, DHCP and ping"
  default_action = "drop"
  rules = {
    10 = local.replies
    20 = { action = "accept", protocol = "tcp", destination_port = "22,443" }
    30 = { action = "accept", protocol = "tcp_udp", destination_port = "53" }
    40 = { action = "accept", protocol = "udp", destination_port = "67" }
    50 = { action = "accept", protocol = "icmp" }
  }
}

resource "vyos_firewall_zones" "main" {
  zones = {
    WAN = {
      interfaces     = ["eth0"]
      default_action = "drop"
      from = {
        LAN   = { ipv4_ruleset = vyos_firewall_ipv4_ruleset.all.name }
        DMZ   = { ipv4_ruleset = vyos_firewall_ipv4_ruleset.all.name }
        LOCAL = { ipv4_ruleset = vyos_firewall_ipv4_ruleset.all.name }
      }
    }
    LAN = {
      interfaces     = ["eth1"]
      default_action = "drop"
      from = {
        WAN   = { ipv4_ruleset = vyos_firewall_ipv4_ruleset.replies.name }
        DMZ   = { ipv4_ruleset = vyos_firewall_ipv4_ruleset.replies.name }
        LOCAL = { ipv4_ruleset = vyos_firewall_ipv4_ruleset.all.name } # the replies of the HTTPS API go through this rule
      }
    }
    DMZ = {
      interfaces     = ["eth2"]
      default_action = "drop"
      from = {
        WAN   = { ipv4_ruleset = vyos_firewall_ipv4_ruleset.to_dmz.name }
        LAN   = { ipv4_ruleset = vyos_firewall_ipv4_ruleset.to_dmz.name }
        LOCAL = { ipv4_ruleset = vyos_firewall_ipv4_ruleset.all.name }
      }
    }
    LOCAL = {
      description    = "The router itself"
      local_zone     = true
      default_action = "drop"
      from = {
        LAN = { ipv4_ruleset = vyos_firewall_ipv4_ruleset.lan_to_router.name }
        WAN = { ipv4_ruleset = vyos_firewall_ipv4_ruleset.replies.name }
        DMZ = { ipv4_ruleset = vyos_firewall_ipv4_ruleset.replies.name }
      }
    }
  }
}
```

## How it operates

- In the zone `LAN`, `from.WAN` controls the traffic **from** the WAN **to** the LAN.
- `default_action` of a zone applies to the traffic from a zone that is not in `from`.
- Each ruleset with `default_action = "drop"` must accept `established` and `related`, or the replies of the other direction stop.
- A zone refers to a different zone with a text, because all zones are in one resource. For the rulesets, use references.

## Examine the result

```text
show firewall zone-policy
show firewall
```

## Zones or chains

Use zones if you think in networks: "the DMZ must not reach the LAN". Use [`vyos_firewall_ipv4_forward`](../resources/firewall_ipv4_forward.md) if you have two or three networks and a short list of rules. VyOS can use the two at the same time: the traffic must then pass the chain and the zone.
