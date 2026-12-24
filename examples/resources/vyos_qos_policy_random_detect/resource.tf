resource "vyos_qos_policy_random_detect" "core" {
  name      = "WRED"
  bandwidth = "1gbit"

  precedences = {
    "0" = { minimum_threshold = 10, maximum_threshold = 30, queue_limit = 120 }
    "5" = { minimum_threshold = 20, maximum_threshold = 60, queue_limit = 240 }
  }
}
