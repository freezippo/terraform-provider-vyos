# The simplest solution for a slow line with high delays.
resource "vyos_qos_policy_cake" "upload" {
  name               = "UPLOAD"
  bandwidth          = "40mbit" # a little less than the line speed
  rtt                = 100
  flow_isolation_nat = true
}
