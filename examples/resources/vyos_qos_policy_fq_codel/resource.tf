resource "vyos_qos_policy_fq_codel" "lan" {
  name   = "LAN-OUT"
  flows  = 1024
  target = 5
}
