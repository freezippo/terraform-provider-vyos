# A certificate from a file. The private key must have the PKCS#8 format.
resource "vyos_pki_certificate" "web" {
  name        = "web"
  certificate = replace(file("server.pem"), "/-----[^-]+-----|\\s/", "")
  private_key = var.private_key
}

# A certificate from Let's Encrypt. VyOS gets and renews it.
resource "vyos_pki_certificate" "vpn" {
  name = "vpn"
  acme = {
    domain_names   = ["vpn.example.com"]
    email          = "admin@example.com"
    listen_address = "203.0.113.2"
  }
}
