# Router 1. On router 2, use the same vrid and addresses, but a lower priority.
resource "vyos_vrrp_group" "lan" {
  name              = "LAN"
  interface         = "eth1"
  vrid              = 10
  priority          = 200
  addresses         = { "10.0.0.1/24" = {} }
  peer_addresses    = ["10.0.0.3"]
  track_interfaces  = ["eth0"]
  health_check_ping = "203.0.113.1"
}
