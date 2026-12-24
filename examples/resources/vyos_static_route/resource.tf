# The default route, with a second gateway that VyOS uses if the first one is not there.
resource "vyos_static_route" "default" {
  prefix      = "0.0.0.0/0"
  description = "Internet"
  next_hop = {
    "203.0.113.1"  = {}
    "198.51.100.1" = { distance = 10 }
  }
}

# Drop the traffic to private networks that have no better route.
resource "vyos_static_route" "rfc1918" {
  prefix    = "10.0.0.0/8"
  blackhole = { distance = 254 }
}
