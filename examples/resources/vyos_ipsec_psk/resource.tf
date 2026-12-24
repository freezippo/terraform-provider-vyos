resource "vyos_ipsec_psk" "site_b" {
  name   = "site-b"
  ids    = ["203.0.113.2", "198.51.100.2"] # the local ID and the remote ID
  secret = var.site_b_psk
}
