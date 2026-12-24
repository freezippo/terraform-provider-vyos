# The LAN uses the address of the WAN port.
resource "vyos_nat_source_rule" "lan" {
  rule                    = 100
  description             = "LAN to the internet"
  outbound_interface_name = "eth0"
  source_address          = "10.0.0.0/16"
  translation_address     = "masquerade"
}

# No NAT for the traffic to the other site. The smaller number has priority.
resource "vyos_nat_source_rule" "vpn" {
  rule                    = 50
  description             = "No NAT into the VPN"
  outbound_interface_name = "eth0"
  destination_address     = "10.1.0.0/16"
  exclude                 = true
}
