resource "vyos_firewall_ipv6_output_raw" "main" {
  default_action = "accept"
  rules = {
    10 = { action = "notrack", protocol = "udp", source_address = "2001:db8:0:1::53", source_port = "53" }
  }
}
