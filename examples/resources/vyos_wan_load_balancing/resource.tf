# Use the two providers at the same time, 2 to 1.
resource "vyos_wan_load_balancing" "main" {
  interface_health = {
    eth0 = {
      nexthop       = "203.0.113.1"
      failure_count = 3
      tests         = { 10 = { type = "ping", target = "192.0.2.1" } }
    }
    eth2 = {
      nexthop       = "198.51.100.1"
      failure_count = 3
      tests         = { 10 = { type = "ping", target = "192.0.2.2" } }
    }
  }

  rules = {
    # Traffic between the internal networks does not use the load balancer.
    10 = { inbound_interface = "eth1", destination_address = "10.0.0.0/8", exclude = true }
    20 = {
      inbound_interface = "eth1"
      interfaces        = { eth0 = { weight = 2 }, eth2 = { weight = 1 } }
    }
  }
}
