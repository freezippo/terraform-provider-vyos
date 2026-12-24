# Three zones: the internet, the LAN and the router itself (LOCAL).
resource "vyos_firewall_ipv4_ruleset" "accept_replies" {
  name           = "REPLIES"
  default_action = "drop"
  rules          = { 10 = { action = "accept", states = ["established", "related"] } }
}

resource "vyos_firewall_ipv4_ruleset" "accept_all" {
  name           = "ALL"
  default_action = "accept"
}

resource "vyos_firewall_zones" "main" {
  zones = {
    WAN = {
      interfaces     = ["eth0"]
      default_action = "drop"
      from = {
        LAN   = { ipv4_ruleset = vyos_firewall_ipv4_ruleset.accept_all.name }
        LOCAL = { ipv4_ruleset = vyos_firewall_ipv4_ruleset.accept_all.name }
      }
    }
    LAN = {
      interfaces     = ["eth1"]
      default_action = "drop"
      from = {
        WAN   = { ipv4_ruleset = vyos_firewall_ipv4_ruleset.accept_replies.name }
        LOCAL = { ipv4_ruleset = vyos_firewall_ipv4_ruleset.accept_all.name }
      }
    }
    LOCAL = {
      local_zone     = true
      default_action = "drop"
      from = {
        LAN = { ipv4_ruleset = vyos_firewall_ipv4_ruleset.accept_all.name } # also the HTTPS API
        WAN = { ipv4_ruleset = vyos_firewall_ipv4_ruleset.accept_replies.name }
      }
    }
  }
}
