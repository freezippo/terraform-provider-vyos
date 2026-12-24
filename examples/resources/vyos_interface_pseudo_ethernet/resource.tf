# A second MAC address on eth1.
resource "vyos_interface_pseudo_ethernet" "lab" {
  name             = "peth0"
  source_interface = "eth1"
  mode             = "bridge"
  addresses        = ["10.0.50.1/24"]
}
