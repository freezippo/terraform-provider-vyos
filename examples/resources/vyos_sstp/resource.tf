resource "vyos_pki_ca" "vpn" {
  name        = "vpn"
  certificate = replace(file("ca.pem"), "/-----[^-]+-----|\\s/", "")
}

resource "vyos_pki_certificate" "vpn" {
  name        = "vpn-server"
  certificate = replace(file("server.pem"), "/-----[^-]+-----|\\s/", "")
  private_key = var.private_key
}

resource "vyos_sstp" "main" {
  port               = 4443 # the HTTPS API uses 443
  ssl_ca_certificate = vyos_pki_ca.vpn.name
  ssl_certificate    = vyos_pki_certificate.vpn.name

  gateway_address = "10.0.240.1"
  client_ip_pools = { USERS = { ranges = ["10.0.240.0/24"] } }
  default_pool    = "USERS"
  name_servers    = ["10.0.0.1"]

  authentication_mode        = "local"
  authentication_protocols   = ["mschap-v2"]
  authentication_local_users = { alice = { password = var.alice_password } }
}
