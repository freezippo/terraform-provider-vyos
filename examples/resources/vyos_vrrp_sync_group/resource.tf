# If one group changes to backup, the other group also changes.
resource "vyos_vrrp_group" "wan" {
  name      = "WAN"
  interface = "eth0"
  vrid      = 20
  priority  = 200
  addresses = { "203.0.113.2/24" = {} }
}

resource "vyos_vrrp_group" "lan" {
  name      = "LAN"
  interface = "eth1"
  vrid      = 10
  priority  = 200
  addresses = { "10.0.0.1/24" = {} }
}

resource "vyos_vrrp_sync_group" "main" {
  name    = "MAIN"
  members = [vyos_vrrp_group.wan.name, vyos_vrrp_group.lan.name]
}
