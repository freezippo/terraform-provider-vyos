resource "vyos_bgp" "main" {
  system_as            = 65000
  parameters_router_id = "10.255.255.1"

  ipv4_unicast = {
    network                = { "203.0.113.0/24" = {} }
    redistribute_connected = {}
  }
  ipv6_unicast = {
    network = { "2001:db8::/32" = {} }
  }
}

resource "vyos_bgp_neighbor" "upstream" {
  address      = "198.51.100.1"
  remote_as    = 65001
  ipv4_unicast = {}
  depends_on   = [vyos_bgp.main]
}
