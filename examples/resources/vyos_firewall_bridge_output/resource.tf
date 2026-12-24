# Traffic from the router itself to a bridge.
resource "vyos_firewall_bridge_output" "main" {
  default_action = "accept"
  rules = {
    10 = { action = "drop", destination_mac_address = "02:00:00:00:00:66" }
  }
}
