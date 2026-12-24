resource "vyos_firewall_bridge_prerouting" "main" {
  default_action = "accept"
  rules = {
    10 = { action = "notrack", protocol = "udp", destination_port = "4789", description = "Do not track VXLAN" }
  }
}
