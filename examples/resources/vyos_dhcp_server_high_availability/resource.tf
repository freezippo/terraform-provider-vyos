# Router 1. On router 2, exchange the addresses and set status = "secondary".
resource "vyos_dhcp_server_network" "lan" {
  name = "LAN"
  subnet = {
    "10.0.0.0/24" = {
      subnet_id             = 1
      option_default_router = "10.0.0.1"
      range                 = { main = { start = "10.0.0.100", stop = "10.0.0.199" } }
    }
  }
}

resource "vyos_dhcp_server_high_availability" "main" {
  name           = "LAN-HA"
  status         = "primary"
  mode           = "active-passive"
  source_address = "10.0.0.2"
  remote         = "10.0.0.3"
  depends_on     = [vyos_dhcp_server_network.lan]
}
