resource "vyos_firewall_ipv6_prerouting_raw" "main" {
  default_action = "accept"
  rules = {
    10 = { action = "notrack", protocol = "udp", destination_address = "2001:db8:0:1::53", destination_port = "53" }
  }
}
