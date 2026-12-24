# A VXLAN segment between two routers, with static remote addresses.
resource "vyos_interface_vxlan" "servers" {
  name           = "vxlan100"
  description    = "Servers at the two sites"
  vni            = 100
  source_address = "10.255.0.1"
  remotes        = ["10.255.0.2"]
  mtu            = 1450
}
