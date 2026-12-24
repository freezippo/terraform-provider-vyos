resource "vyos_vrf" "customer" {
  name  = "customer-a"
  table = 201
}

resource "vyos_vrf_ospf" "customer" {
  vrf                    = vyos_vrf.customer.name
  parameters_router_id   = "10.0.30.1"
  areas                  = { "0" = { networks = ["10.0.30.0/24"] } }
  redistribute_connected = {}
}
