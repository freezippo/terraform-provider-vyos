resource "vyos_vrf" "customer" {
  name  = "customer-a"
  table = 201
}

resource "vyos_interface_ethernet" "customer" {
  name      = "eth2"
  addresses = ["10.0.30.1/24"]
  vrf       = vyos_vrf.customer.name
}

resource "vyos_vrf_isis" "customer" {
  vrf        = vyos_vrf.customer.name
  net        = "49.0002.0100.0003.0001.00"
  interfaces = { (vyos_interface_ethernet.customer.name) = {} }
}
