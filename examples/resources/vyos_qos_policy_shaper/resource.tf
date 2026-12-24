resource "vyos_qos_policy_shaper" "wan" {
  name               = "WAN-OUT"
  bandwidth          = "100mbit"
  default_bandwidth  = "20%"
  default_ceiling    = "100%"
  default_queue_type = "fq-codel"

  classes = {
    "10" = {
      description = "Voice"
      bandwidth   = "10%"
      ceiling     = "30%"
      priority    = 1
      matches     = { voice = { ip_dscp = "EF" } }
    }
    "20" = {
      description = "Web"
      bandwidth   = "50%"
      ceiling     = "100%"
      matches     = { https = { ip_protocol = "tcp", ip_destination_port = 443 } }
    }
  }
}
