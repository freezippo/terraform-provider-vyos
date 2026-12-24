# The tunnel interface for a route-based IPsec VPN. See vyos_ipsec_site_to_site_peer.
resource "vyos_interface_vti" "site_b" {
  name        = "vti1"
  description = "IPsec to site B"
  addresses   = ["10.0.255.5/30"]
  mtu         = 1400
}
