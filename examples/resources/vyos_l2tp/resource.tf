# L2TP has no encryption. Thus vyos_ipsec must exist.
resource "vyos_ipsec" "main" {
  interfaces = ["eth0"]
}

resource "vyos_l2tp" "main" {
  outside_address = "203.0.113.2"
  gateway_address = "10.0.250.1"
  client_ip_pools = { USERS = { ranges = ["10.0.250.0/24"] } }
  default_pool    = "USERS"
  name_servers    = ["10.0.0.1"]

  ipsec_settings_authentication_mode              = "pre-shared-secret"
  ipsec_settings_authentication_pre_shared_secret = var.l2tp_psk

  authentication_mode        = "local"
  authentication_local_users = { alice = { password = var.alice_password } }

  depends_on = [vyos_ipsec.main]
}
