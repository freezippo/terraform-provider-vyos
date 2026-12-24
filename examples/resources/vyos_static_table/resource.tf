# The traffic from the guest network uses the second provider.
resource "vyos_static_table" "isp2" {
  table       = 100
  description = "Second provider"
  routes = {
    "0.0.0.0/0" = { next_hop = { "198.51.100.1" = {} } }
  }
}

resource "vyos_policy_route" "guests" {
  name       = "GUESTS"
  interfaces = ["eth1.20"]
  rules = {
    10 = { source_address = "10.0.20.0/24", set_table = vyos_static_table.isp2.table }
  }
}
