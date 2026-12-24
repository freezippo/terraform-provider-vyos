# LDP on the interfaces to the other core routers.
resource "vyos_mpls" "core" {
  interfaces                           = ["eth2", "eth3"]
  ldp_router_id                        = "10.255.255.1"
  ldp_discovery_transport_ipv4_address = "10.255.255.1"
  ldp_interfaces                       = { eth2 = {}, eth3 = {} }
  ldp_neighbor                         = { "10.255.255.2" = { password = var.ldp_password } }
}
