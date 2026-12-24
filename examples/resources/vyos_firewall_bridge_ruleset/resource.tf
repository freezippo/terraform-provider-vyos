resource "vyos_firewall_bridge_ruleset" "guests" {
  name           = "GUEST-PORTS"
  default_action = "return"
  rules = {
    10 = { action = "drop", ethernet_type = "ipv6" }
  }
}

resource "vyos_firewall_bridge_forward" "main" {
  default_action = "accept"
  rules = {
    10 = { action = "jump", jump_target = vyos_firewall_bridge_ruleset.guests.name, vlan_id = "20" }
  }
}
