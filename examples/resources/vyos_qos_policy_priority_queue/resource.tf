# Class 1 always goes first.
resource "vyos_qos_policy_priority_queue" "voice" {
  name               = "VOICE-FIRST"
  default_queue_type = "fair-queue"

  classes = {
    "1" = { matches = { voice = { ip_dscp = "EF" } } }
  }
}
