resource "vyos_pki_ca" "internal" {
  name        = "internal"
  description = "Internal CA"
  # VyOS wants the text between the BEGIN and END lines, without line breaks.
  certificate = replace(file("ca.pem"), "/-----[^-]+-----|\\s/", "")
}
