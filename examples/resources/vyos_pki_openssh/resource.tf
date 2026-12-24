resource "vyos_pki_openssh" "rpki" {
  name        = "rpki"
  public_type = "ssh-rsa"
  public_key  = split(" ", file("id_rsa.pub"))[1]
}
