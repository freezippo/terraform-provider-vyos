resource "vyos_firewall_ipv6_address_group" "servers" {
  name      = "SERVERS6"
  addresses = ["2001:db8:0:1::80", "2001:db8:0:1::100-2001:db8:0:1::1ff"]
}
