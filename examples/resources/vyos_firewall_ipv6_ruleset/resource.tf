resource "vyos_firewall_ipv6_ruleset" "servers" {
  name           = "SERVERS6"
  default_action = "drop"
  rules = {
    10 = { action = "accept", protocol = "tcp", destination_port = "443" }
    20 = { action = "accept", protocol = "ipv6-icmp" }
  }
}
