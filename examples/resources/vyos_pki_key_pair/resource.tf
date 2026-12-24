# The public key of a different site, for IPsec with RSA or ECDSA keys.
resource "vyos_pki_key_pair" "site_b" {
  name       = "site-b"
  public_key = replace(file("site-b.pub.pem"), "/-----[^-]+-----|\\s/", "")
}
