# IKEv2 for the built-in VPN clients of Windows, macOS, iOS and Android.
resource "vyos_pki_ca" "vpn" {
  name        = "vpn"
  certificate = replace(file("ca.pem"), "/-----[^-]+-----|\\s/", "")
}

resource "vyos_pki_certificate" "vpn" {
  name        = "vpn-server"
  certificate = replace(file("server.pem"), "/-----[^-]+-----|\\s/", "")
  private_key = var.private_key
}

resource "vyos_ipsec_ike_group" "users" {
  name         = "IKE-USERS"
  key_exchange = "ikev2"
  proposal     = { 10 = { encryption = "aes256", hash = "sha256", dh_group = 14 } }
}

resource "vyos_ipsec_esp_group" "users" {
  name     = "ESP-USERS"
  pfs      = "disable"
  proposal = { 10 = { encryption = "aes256", hash = "sha256" } }
}

resource "vyos_ipsec_remote_access_pool" "users" {
  name         = "USERS"
  prefix       = "10.0.220.0/24"
  name_servers = ["10.0.0.1"]
}

resource "vyos_ipsec_remote_access_connection" "users" {
  name          = "USERS"
  description   = "Remote users"
  local_address = "203.0.113.2"
  ike_group     = vyos_ipsec_ike_group.users.name
  esp_group     = vyos_ipsec_esp_group.users.name
  pools         = [vyos_ipsec_remote_access_pool.users.name]

  authentication_local_id             = "vpn.example.com" # the name in the certificate
  authentication_server_mode          = "x509"
  authentication_x509_ca_certificates = [vyos_pki_ca.vpn.name]
  authentication_x509_certificate     = vyos_pki_certificate.vpn.name
  authentication_client_mode          = "eap-mschapv2"
  authentication_local_users = {
    alice = { password = var.alice_password }
  }
}
