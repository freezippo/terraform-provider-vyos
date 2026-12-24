resource "vyos_qos_policy_round_robin" "servers" {
  name               = "SERVERS"
  default_queue_type = "fair-queue"

  classes = {
    "10" = { quantum = 3000, matches = { web = { ip_source_address = "10.0.10.80/32" } } }
    "20" = { quantum = 1500, matches = { mail = { ip_source_address = "10.0.10.25/32" } } }
  }
}
