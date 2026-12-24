resource "vyos_static_table" "isp2" {
  table   = 100
  routes6 = { "::/0" = { next_hop = { "2001:db8:2::1" = {} } } }
}

resource "vyos_policy_route6" "lan" {
  name       = "LAN6"
  interfaces = ["eth1"]
  rules = {
    10 = { source_address = "2001:db8:2:1::/64", set_table = vyos_static_table.isp2.table }
  }
}
