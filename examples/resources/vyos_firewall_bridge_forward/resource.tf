# Traffic between the ports of a bridge.
resource "vyos_firewall_bridge_forward" "main" {
  default_action = "accept"
  rules = {
    10 = { action = "drop", vlan_id = "20", destination_mac_address = "02:00:00:00:00:10" }
    20 = { action = "drop", ethernet_type = "ipv6", inbound_interface_name = "eth3" }
  }
}
