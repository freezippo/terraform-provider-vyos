resource "vyos_static_table" "isp2" {
  table   = 100
  routes6 = { "::/0" = { next_hop = { "2001:db8:2::1" = {} } } }
}

resource "vyos_policy_local_route6" "main" {
  rules = {
    10 = { source_addresses = ["2001:db8:2::2"], set_table = vyos_static_table.isp2.table }
  }
}
