resource "vyos_ospfv3" "main" {
  parameters_router_id = "10.255.255.1"
  areas                = { "0" = {} }

  interfaces = {
    eth1 = { area = "0", passive = true }
    eth2 = { area = "0", cost = 10 }
  }

  redistribute_connected = {}
}
