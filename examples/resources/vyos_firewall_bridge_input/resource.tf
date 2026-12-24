# Traffic from a bridge to the router itself.
resource "vyos_firewall_bridge_input" "main" {
  default_action = "accept"
  rules = {
    10 = { action = "drop", source_mac_address = "02:00:00:00:00:66", log = true }
  }
}
