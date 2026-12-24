# The connections continue if the second router takes the VRRP addresses.
resource "vyos_vrrp_group" "lan" {
  name      = "LAN"
  interface = "eth1"
  vrid      = 10
  addresses = { "10.0.0.1/24" = {} }
}

resource "vyos_vrrp_sync_group" "main" {
  name    = "MAIN"
  members = [vyos_vrrp_group.lan.name]
}

resource "vyos_conntrack_sync" "main" {
  failover_mechanism_vrrp_sync_group = vyos_vrrp_sync_group.main.name
  interfaces                         = { eth3 = { peer = "10.0.254.2" } } # a direct link
  accept_protocols                   = ["tcp", "udp", "icmp"]
  ignore_addresses                   = ["10.0.0.1"]
}
