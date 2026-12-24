resource "vyos_firewall_ipv6_network_group" "internal" {
  name     = "INTERNAL6"
  networks = ["2001:db8::/32", "fc00::/7"]
}
