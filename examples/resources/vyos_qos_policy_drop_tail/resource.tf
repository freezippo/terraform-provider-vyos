resource "vyos_qos_policy_drop_tail" "simple" {
  name        = "FIFO"
  queue_limit = 1000
}
