resource "vyos_pki_ca" "vpn" {
  name        = "vpn"
  certificate = replace(file("ca.pem"), "/-----[^-]+-----|\\s/", "")
}

resource "vyos_pki_certificate" "vpn" {
  name        = "vpn-server"
  certificate = replace(file("server.pem"), "/-----[^-]+-----|\\s/", "")
  private_key = var.private_key
}

resource "vyos_openconnect" "main" {
  # The default port is 443. The HTTPS API uses the same port.
  listen_ports_tcp = 4443
  listen_ports_udp = 4443

  ssl_ca_certificates = [vyos_pki_ca.vpn.name]
  ssl_certificate     = vyos_pki_certificate.vpn.name

  authentication_mode_local  = "password"
  authentication_local_users = { alice = { password = var.alice_password } }

  network_settings_client_ip_settings_subnet = "10.0.230.0/24"
  network_settings_name_servers              = ["10.0.0.1"]
  network_settings_push_routes               = ["10.0.0.0/16"]
}
