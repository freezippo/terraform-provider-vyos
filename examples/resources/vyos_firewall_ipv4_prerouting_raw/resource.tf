# Do not track the DNS traffic of a busy resolver. This keeps the connection table small.
resource "vyos_firewall_ipv4_prerouting_raw" "main" {
  default_action = "accept"
  rules = {
    10 = { action = "notrack", protocol = "udp", destination_address = "10.0.0.53", destination_port = "53" }
    20 = { action = "drop", source_address = "192.0.2.0/24", description = "Drop early, without connection tracking" }
  }
}
