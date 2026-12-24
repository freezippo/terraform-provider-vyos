# A bridge that knows VLANs: eth2 is a trunk port, eth3 is an access port for VLAN 10.
resource "vyos_interface_bridge" "lan" {
  name        = "br0"
  description = "LAN bridge"
  enable_vlan = true
  stp         = true

  members = {
    eth2 = { allowed_vlans = ["10", "20"] }
    eth3 = { native_vlan = 10 }
  }

  vif = {
    "10" = { addresses = ["10.0.10.1/24"] }
    "20" = { addresses = ["10.0.20.1/24"] }
  }
}
