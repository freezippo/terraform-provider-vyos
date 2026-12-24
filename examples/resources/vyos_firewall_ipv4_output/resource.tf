# Traffic from the router itself. Permit DNS only to the correct servers.
resource "vyos_firewall_ipv4_output" "main" {
  default_action = "accept"

  rules = {
    10 = { action = "accept", protocol = "tcp_udp", destination_port = "53", destination_address = "10.0.0.53" }
    20 = { action = "drop", protocol = "tcp_udp", destination_port = "53", log = true }
  }
}
