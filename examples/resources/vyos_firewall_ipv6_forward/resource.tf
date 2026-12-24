resource "vyos_firewall_ipv6_forward" "main" {
  default_action = "drop"

  rules = {
    10 = { action = "accept", states = ["established", "related"] }
    20 = { action = "accept", protocol = "ipv6-icmp" }
    30 = { action = "accept", inbound_interface_name = "eth1", outbound_interface_name = "eth0" }
  }
}
