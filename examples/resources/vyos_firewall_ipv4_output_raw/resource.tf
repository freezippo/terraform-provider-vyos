resource "vyos_firewall_ipv4_output_raw" "main" {
  default_action = "accept"
  rules = {
    10 = { action = "notrack", protocol = "udp", source_address = "10.0.0.53", source_port = "53" }
  }
}
