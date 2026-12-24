# Two ports to a switch with LACP. The VLANs are on the bond.
resource "vyos_interface_bonding" "core" {
  name        = "bond0"
  description = "Core switch"
  members     = ["eth2", "eth3"]
  mode        = "802.3ad"
  hash_policy = "layer3+4"
  lacp_rate   = "fast"
  min_links   = 1

  vif = {
    "100" = { description = "Transit", addresses = ["10.0.100.1/24"] }
  }
}
