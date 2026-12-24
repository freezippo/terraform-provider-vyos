resource "vyos_vrf" "guests" {
  name  = "guests"
  table = 200
}

resource "vyos_vrf_static_route6" "default" {
  vrf      = vyos_vrf.guests.name
  prefix   = "::/0"
  next_hop = { "2001:db8:20::fe" = {} }
}
