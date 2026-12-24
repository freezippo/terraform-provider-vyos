resource "vyos_bgp" "main" {
  system_as            = 65000
  parameters_router_id = "10.255.255.1"
}

# Announce only our own prefix.
resource "vyos_prefix_list" "own" {
  name = "OWN"
  rule = { 10 = { action = "permit", prefix = "203.0.113.0/24" } }
}

# An external peer.
resource "vyos_bgp_neighbor" "upstream" {
  address     = "198.51.100.1"
  description = "Upstream provider"
  remote_as   = 65001
  password    = var.bgp_password

  ipv4_unicast = {
    prefix_list_export           = vyos_prefix_list.own.name
    maximum_prefix               = 1000
    soft_reconfiguration_inbound = true
  }

  depends_on = [vyos_bgp.main]
}

# An internal peer.
resource "vyos_bgp_neighbor" "core" {
  address       = "10.255.255.2"
  remote_as     = "internal"
  update_source = "10.255.255.1"
  ipv4_unicast  = { nexthop_self = {} }
  depends_on    = [vyos_bgp.main]
}
