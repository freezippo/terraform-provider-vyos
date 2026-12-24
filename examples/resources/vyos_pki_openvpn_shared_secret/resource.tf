# generate pki openvpn shared-secret
resource "vyos_pki_openvpn_shared_secret" "tls_crypt" {
  name    = "tls-crypt"
  key     = var.openvpn_key
  version = "1"
}
