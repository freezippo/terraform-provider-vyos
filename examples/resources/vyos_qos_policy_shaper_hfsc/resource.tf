resource "vyos_qos_policy_shaper_hfsc" "wan" {
  name                 = "HFSC-OUT"
  bandwidth            = "100mbit"
  default_linkshare_m2 = "20mbit"

  classes = {
    "10" = {
      linkshare_m2 = "50mbit"
      matches      = { servers = { ip_source_address = "10.0.10.0/24" } }
    }
  }
}
