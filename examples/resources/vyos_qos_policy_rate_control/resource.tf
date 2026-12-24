resource "vyos_qos_policy_rate_control" "slow" {
  name      = "SLOW-10M"
  bandwidth = "10mbit"
  burst     = "15k"
  latency   = 50
}
