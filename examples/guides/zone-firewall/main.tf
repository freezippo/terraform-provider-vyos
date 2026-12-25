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
