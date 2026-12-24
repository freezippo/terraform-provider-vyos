resource "vyos_qos_policy_fair_queue" "lan" {
  name          = "FAIR"
  hash_interval = 10
  queue_limit   = 127
}
