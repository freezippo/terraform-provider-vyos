resource "vyos_vrf" "customer" {
  name  = "customer-a"
  table = 201
}

resource "vyos_vrf_bgp" "customer" {
  vrf                  = vyos_vrf.customer.name
  system_as            = 65000
  parameters_router_id = "10.0.30.1"
  ipv4_unicast         = { redistribute_connected = {} }
}
