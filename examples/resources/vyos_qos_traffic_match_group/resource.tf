# The same conditions for many policies.
resource "vyos_qos_traffic_match_group" "voice" {
  name = "VOICE"
  matches = {
    rtp = { ip_dscp = "EF" }
    sip = { ip_protocol = "udp", ip_destination_port = 5060 }
  }
}

resource "vyos_qos_policy_shaper" "wan" {
  name              = "WAN-OUT"
  bandwidth         = "100mbit"
  default_bandwidth = "80%"
  classes = {
    "10" = { bandwidth = "20%", match_groups = [vyos_qos_traffic_match_group.voice.name] }
  }
}
