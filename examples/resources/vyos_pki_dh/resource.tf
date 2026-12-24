# openssl dhparam -out dh.pem 2048
resource "vyos_pki_dh" "vpn" {
  name       = "vpn"
  parameters = replace(file("dh.pem"), "/-----[^-]+-----|\\s/", "")
}
