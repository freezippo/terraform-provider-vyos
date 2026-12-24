# The second router gets the firewall, NAT and DHCP configuration of this router.
resource "vyos_config_sync" "router2" {
  mode              = "load"
  secondary_address = "10.0.254.2"
  secondary_key     = var.router2_api_key

  section_firewall = true
  section_nat      = true
  section_service  = { dhcp_server = true, dns = true }
}
