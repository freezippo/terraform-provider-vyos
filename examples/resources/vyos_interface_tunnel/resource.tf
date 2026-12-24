# A GRE tunnel to a different site.
resource "vyos_interface_tunnel" "site_b" {
  name              = "tun0"
  description       = "Site B"
  encapsulation     = "gre"
  source_address    = "203.0.113.2"
  remote            = "198.51.100.2"
  addresses         = ["10.0.255.1/30"]
  mtu               = 1400
  parameters_ip_key = 10
}
