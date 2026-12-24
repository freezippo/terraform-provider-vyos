resource "vyos_dhcp_relay" "main" {
  listen_interfaces   = ["eth1", "eth1.10"]
  upstream_interfaces = ["eth2"]
  servers             = ["10.0.100.67"]
}
