resource "vyos_firewall_ipv6_output" "main" {
  default_action = "accept"
  rules = {
    10 = { action = "drop", protocol = "tcp", destination_port = "25", log = true }
  }
}
