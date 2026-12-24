resource "vyos_vrf" "guests" {
  name  = "guests"
  table = 200
}

resource "vyos_vrf_static_route" "default" {
  vrf      = vyos_vrf.guests.name
  prefix   = "0.0.0.0/0"
  next_hop = { "10.0.20.254" = {} }
}
