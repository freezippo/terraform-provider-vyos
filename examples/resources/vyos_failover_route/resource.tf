# VyOS examines the two gateways. It removes a gateway from the routing table if the target does not reply.
resource "vyos_failover_route" "default" {
  prefix = "0.0.0.0/0"
  next_hops = {
    "203.0.113.1" = {
      interface     = "eth0"
      metric        = 10
      check_type    = "icmp"
      check_targets = { "192.0.2.1" = {} }
      check_timeout = 5
    }
    "198.51.100.1" = {
      interface     = "eth2"
      metric        = 20
      check_type    = "icmp"
      check_targets = { "192.0.2.2" = {} }
    }
  }
}
