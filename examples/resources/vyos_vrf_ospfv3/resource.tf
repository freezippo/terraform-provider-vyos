resource "vyos_vrf" "customer" {
  name  = "customer-a"
  table = 201
}

resource "vyos_interface_ethernet" "customer" {
  name      = "eth2"
  addresses = ["2001:db8:30::1/64"]
  vrf       = vyos_vrf.customer.name
}

resource "vyos_vrf_ospfv3" "customer" {
  vrf                  = vyos_vrf.customer.name
  parameters_router_id = "10.0.30.1"
  interfaces           = { (vyos_interface_ethernet.customer.name) = { area = "0" } }
}
