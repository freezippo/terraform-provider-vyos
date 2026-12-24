# Port forwarding to a web server.
resource "vyos_nat_destination_rule" "web" {
  rule                   = 100
  description            = "Web server"
  inbound_interface_name = "eth0"
  protocol               = "tcp"
  destination_port       = "443"
  translation_address    = "10.0.0.80"
  translation_port       = "8443"
}

# Distribute the connections to two servers.
resource "vyos_nat_destination_rule" "mail" {
  rule                   = 110
  inbound_interface_name = "eth0"
  protocol               = "tcp"
  destination_port       = "25"
  load_balance_hash      = ["source-address"]
  load_balance_backend = {
    "10.0.0.25" = { weight = 50 }
    "10.0.0.26" = { weight = 50 }
  }
}
