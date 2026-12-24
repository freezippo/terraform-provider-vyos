# Send the web traffic of the LAN through the second provider.
resource "vyos_static_table" "isp2" {
  table  = 100
  routes = { "0.0.0.0/0" = { next_hop = { "198.51.100.1" = {} } } }
}

resource "vyos_policy_route" "lan" {
  name       = "LAN"
  interfaces = ["eth1"]
  rules = {
    # Traffic between the internal networks uses the normal routing table.
    10 = { destination_address = "10.0.0.0/8", set_table = "main" }
    20 = { protocol = "tcp", destination_port = "80,443", set_table = vyos_static_table.isp2.table }
  }
}
