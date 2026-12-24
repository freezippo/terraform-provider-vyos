# A DSL or fiber line with PPPoE. The provider also delegates an IPv6 prefix.
resource "vyos_interface_pppoe" "wan" {
  name                    = "pppoe0"
  description             = "Internet"
  source_interface        = "eth0"
  authentication_username = "customer@example.net"
  authentication_password = var.pppoe_password
  mtu                     = 1492
  ip_adjust_mss           = "clamp-mss-to-pmtu"
  ipv6_address_autoconf   = true

  dhcpv6_options_pd = {
    "0" = {
      length     = 56
      interfaces = { eth1 = { sla_id = 1, address = "1" } }
    }
  }
}
