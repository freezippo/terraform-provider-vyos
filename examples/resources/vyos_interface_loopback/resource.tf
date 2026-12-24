resource "vyos_interface_loopback" "lo" {
  name        = "lo"
  description = "Router ID"
  addresses   = ["10.255.255.1/32"]
}
