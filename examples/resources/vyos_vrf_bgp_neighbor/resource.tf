resource "vyos_vrf" "customer" {
  name  = "customer-a"
  table = 201
}

resource "vyos_vrf_bgp" "customer" {
  vrf       = vyos_vrf.customer.name
  system_as = 65000
}

resource "vyos_vrf_bgp_neighbor" "customer" {
  vrf          = vyos_vrf_bgp.customer.vrf # also makes the correct sequence
  address      = "10.0.30.2"
  remote_as    = 65010
  ipv4_unicast = { maximum_prefix = 100 }
}
