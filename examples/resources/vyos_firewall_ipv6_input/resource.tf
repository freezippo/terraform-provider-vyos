resource "vyos_firewall_ipv6_input" "main" {
  default_action = "drop"

  rules = {
    10 = { action = "accept", states = ["established", "related"] }
    20 = { action = "accept", protocol = "ipv6-icmp", description = "Neighbor discovery needs ICMPv6" }
    30 = { action = "accept", protocol = "tcp", destination_port = "22,443", source_address = "2001:db8:0:1::/64" }
    40 = { action = "accept", protocol = "udp", destination_port = "546", source_address = "fe80::/10", description = "DHCPv6 client" }
  }
}
