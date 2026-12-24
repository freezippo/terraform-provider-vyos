resource "vyos_dhcpv6_relay" "main" {
  listen_interfaces   = { eth1 = {} }
  upstream_interfaces = { eth2 = { addresses = ["2001:db8:100::67"] } }
}
