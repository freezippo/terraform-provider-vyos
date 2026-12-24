resource "vyos_bfd_profile" "fast" {
  name              = "fast"
  interval_transmit = 100
  interval_receive  = 100
}

resource "vyos_bfd_peer" "core" {
  address          = "10.0.100.2"
  source_interface = "eth1"
  profile          = vyos_bfd_profile.fast.name
}
