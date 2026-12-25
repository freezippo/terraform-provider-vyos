terraform {
  required_providers {
    vyos = { source = "freezippo/vyos" }
  }
}

provider "vyos" {
  url          = "https://10.0.0.1"
  ca_cert_file = "router-ca.pem"
}

resource "vyos_interface_dummy" "first" {
  name        = "dum0"
  description = "My first resource"
  addresses   = ["192.0.2.1/32"]
}
