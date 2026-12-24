resource "vyos_vrf" "guests" {
  name        = "guests"
  description = "Guest networks"
  table       = 200
}

resource "vyos_interface_ethernet" "guests" {
  name      = "eth2"
  addresses = ["10.0.20.1/24"]
  vrf       = vyos_vrf.guests.name
}
