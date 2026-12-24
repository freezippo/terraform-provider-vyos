# Traffic through the router.
resource "vyos_firewall_ipv4_forward" "main" {
  default_action = "drop"
  default_log    = true

  rules = {
    10 = { action = "accept", states = ["established", "related"] }
    20 = { action = "drop", states = ["invalid"] }
    30 = {
      description             = "LAN to the internet"
      action                  = "accept"
      inbound_interface_name  = "eth1"
      outbound_interface_name = "eth0"
    }
    40 = {
      description         = "Internet to the web server, after the destination NAT"
      action              = "accept"
      protocol            = "tcp"
      destination_address = "10.0.0.80"
      destination_port    = "80,443"
    }
  }
}
