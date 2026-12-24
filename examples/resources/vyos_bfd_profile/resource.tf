resource "vyos_bfd_profile" "fast" {
  name                = "fast"
  interval_transmit   = 100
  interval_receive    = 100
  interval_multiplier = 3
}
