# The router has an address from each provider. Send each reply through the correct provider.
resource "vyos_static_table" "isp2" {
  table  = 100
  routes = { "0.0.0.0/0" = { next_hop = { "198.51.100.1" = {} } } }
}

resource "vyos_policy_local_route" "main" {
  rules = {
    10 = { source_addresses = ["198.51.100.2"], set_table = vyos_static_table.isp2.table }
  }
}
