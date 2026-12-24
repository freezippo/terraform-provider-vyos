resource "vyos_system_conntrack" "main" {
  table_size                = 524288
  hash_size                 = 65536
  modules_ftp               = true
  tcp_half_open_connections = 1024

  timeout_ipv4_rules = {
    10 = { destination_address = "10.0.0.80", protocol_tcp_established = 3600 }
  }
}
