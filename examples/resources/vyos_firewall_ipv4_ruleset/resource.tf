# A ruleset for many chains or zones. A rule with the action "jump" uses it.
resource "vyos_firewall_ipv4_ruleset" "guests" {
  name           = "GUESTS"
  description    = "Guests can use only the internet"
  default_action = "accept"

  rules = {
    10 = { action = "drop", destination_address = "10.0.0.0/8" }
    20 = { action = "reject", protocol = "tcp", destination_port = "25" }
  }
}

resource "vyos_firewall_ipv4_forward" "main" {
  default_action = "accept"
  rules = {
    100 = { action = "jump", jump_target = vyos_firewall_ipv4_ruleset.guests.name, inbound_interface_name = "eth1.20" }
  }
}
