resource "vyos_qos_policy_limiter" "guests" {
  name              = "GUESTS-IN"
  default_bandwidth = "20mbit"
  default_burst     = "50k"

  classes = {
    "10" = {
      bandwidth = "1mbit"
      matches   = { dns = { ip_protocol = "udp", ip_destination_port = 53 } }
    }
  }
}
