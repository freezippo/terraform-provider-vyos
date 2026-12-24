# For a lab: simulate a satellite link.
resource "vyos_qos_policy_network_emulator" "satellite" {
  name      = "SATELLITE"
  bandwidth = "10mbit"
  delay     = 600
  loss      = 1
}
