# A route-based VPN: the routing table selects the traffic, and VyOS sends it through vti1.
resource "vyos_ipsec" "main" {
  options_disable_route_autoinstall = true
}

resource "vyos_ipsec_ike_group" "main" {
  name                = "IKE"
  key_exchange        = "ikev2"
  dead_peer_detection = { action = "restart" }
  proposal            = { 10 = { encryption = "aes256gcm128", hash = "sha256", dh_group = 19 } }
}

resource "vyos_ipsec_esp_group" "main" {
  name     = "ESP"
  proposal = { 10 = { encryption = "aes256gcm128", hash = "sha256" } }
}

resource "vyos_ipsec_psk" "site_b" {
  name   = "site-b"
  ids    = ["203.0.113.2", "198.51.100.2"]
  secret = var.site_b_psk
}

resource "vyos_interface_vti" "site_b" {
  name      = "vti1"
  addresses = ["10.0.255.5/30"]
}

resource "vyos_ipsec_site_to_site_peer" "site_b" {
  name                     = "site-b"
  authentication_mode      = "pre-shared-secret"
  authentication_local_id  = "203.0.113.2"
  authentication_remote_id = "198.51.100.2"
  connection_type          = "initiate"
  ike_group                = vyos_ipsec_ike_group.main.name
  local_address            = "203.0.113.2"
  remote_addresses         = ["198.51.100.2"]
  vti_bind                 = vyos_interface_vti.site_b.name
  vti_esp_group            = vyos_ipsec_esp_group.main.name

  depends_on = [vyos_ipsec_psk.site_b, vyos_ipsec.main]
}

resource "vyos_static_route" "site_b" {
  prefix    = "10.1.0.0/16"
  interface = { (vyos_interface_vti.site_b.name) = {} }
}
