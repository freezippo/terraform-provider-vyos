# A remote access server. Each user has a certificate from the CA.
resource "vyos_pki_ca" "vpn" {
  name        = "vpn"
  certificate = replace(file("ca.pem"), "/-----[^-]+-----|\\s/", "")
}

resource "vyos_pki_certificate" "vpn" {
  name        = "vpn-server"
  certificate = replace(file("server.pem"), "/-----[^-]+-----|\\s/", "")
  private_key = var.private_key
}

resource "vyos_pki_dh" "vpn" {
  name       = "vpn"
  parameters = replace(file("dh.pem"), "/-----[^-]+-----|\\s/", "")
}

resource "vyos_interface_openvpn" "users" {
  name        = "vtun0"
  description = "Remote users"
  mode        = "server"
  local_port  = 1194
  protocol    = "udp"

  tls_ca_certificates = [vyos_pki_ca.vpn.name]
  tls_certificate     = vyos_pki_certificate.vpn.name
  tls_dh_params       = vyos_pki_dh.vpn.name

  server_subnets      = ["10.0.210.0/24"]
  server_topology     = "subnet"
  server_name_servers = ["10.0.0.1"]
  server_push_routes  = { "10.0.0.0/16" = {} }

  # The key is the common name in the certificate of the user.
  server_clients = {
    alice = { ip = ["10.0.210.10"] }
  }
}
