# A cable between the default VRF and the VRF "guests".
resource "vyos_vrf" "guests" {
  name  = "guests"
  table = 200
}

resource "vyos_virtual_ethernets" "main" {
  interfaces = {
    veth10 = { peer_name = "veth11", addresses = ["10.0.254.1/30"] }
    veth11 = { peer_name = "veth10", addresses = ["10.0.254.2/30"], vrf = vyos_vrf.guests.name }
  }
}
