# Traffic to the router itself.
resource "vyos_firewall_network_group" "management" {
  name     = "MANAGEMENT"
  networks = ["10.0.0.0/24"]
}

resource "vyos_firewall_ipv4_input" "main" {
  default_action = "drop"

  rules = {
    10 = { action = "accept", states = ["established", "related"] }
    20 = { action = "drop", states = ["invalid"] }
    30 = {
      description                = "SSH and the HTTPS API. OpenTofu needs this rule."
      action                     = "accept"
      protocol                   = "tcp"
      destination_port           = "22,443"
      source_group_network_group = vyos_firewall_network_group.management.name
    }
    40 = { action = "accept", protocol = "icmp", icmp_type_name = "echo-request", limit_rate = "10/second" }
    50 = { action = "accept", protocol = "udp", destination_port = "53,67", inbound_interface_name = "eth1" }
  }
}
