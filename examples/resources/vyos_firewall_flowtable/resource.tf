# Established connections between the two ports bypass most of the firewall. This makes the router faster.
resource "vyos_firewall_flowtable" "main" {
  name       = "FAST"
  interfaces = ["eth0", "eth1"]
  offload    = "software"
}

resource "vyos_firewall_ipv4_forward" "main" {
  default_action = "drop"
  rules = {
    10 = { action = "offload", offload_target = vyos_firewall_flowtable.main.name, states = ["established", "related"] }
    20 = { action = "accept", states = ["established", "related"] }
    30 = { action = "accept", inbound_interface_name = "eth1" }
  }
}
