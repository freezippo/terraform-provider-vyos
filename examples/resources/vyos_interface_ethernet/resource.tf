# The LAN port with a static address and two VLANs.
resource "vyos_interface_ethernet" "lan" {
  name        = "eth1"
  description = "LAN"
  addresses   = ["10.0.0.1/24", "2001:db8:0:1::1/64"]

  vif = {
    "10" = { description = "Servers", addresses = ["10.0.10.1/24"] }
    "20" = { description = "Guests", addresses = ["10.0.20.1/24"] }
  }

  # A new VyOS installation writes these settings. Keep them.
  offload_gro = true
  offload_gso = true
  offload_sg  = true
  offload_tso = true
}

# The WAN port gets its address from the provider.
resource "vyos_interface_ethernet" "wan" {
  name        = "eth0"
  description = "WAN"
  addresses   = ["dhcp"]
}
