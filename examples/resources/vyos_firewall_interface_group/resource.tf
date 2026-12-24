resource "vyos_firewall_interface_group" "lan" {
  name       = "LAN"
  interfaces = ["eth1", "eth1.10", "wg0"]
}

resource "vyos_firewall_ipv4_forward" "main" {
  default_action = "drop"
  rules = {
    10 = { action = "accept", states = ["established", "related"] }
    20 = { action = "accept", inbound_interface_group = vyos_firewall_interface_group.lan.name }
  }
}
