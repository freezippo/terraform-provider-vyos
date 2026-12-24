# 1:1 NAT between a public address and a server.
resource "vyos_nat_static_rule" "server" {
  rule                = 10
  description         = "Server with its own public address"
  inbound_interface   = "eth0"
  destination_address = "203.0.113.10"
  translation_address = "10.0.0.10"
}
