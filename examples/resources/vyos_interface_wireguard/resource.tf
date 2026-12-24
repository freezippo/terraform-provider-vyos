resource "vyos_interface_wireguard" "vpn" {
  name        = "wg0"
  description = "Site B and administrators"
  addresses   = ["10.0.200.1/24"]
  port        = 51820
  private_key = var.wireguard_private_key # wg genkey

  peers = {
    site-b = {
      public_key           = "eXaLw0zJHmEjzD5s0bVYeA4HfS3pT2x2WIbdJhKq5E4="
      address              = "198.51.100.2"
      port                 = 51820
      allowed_ips          = ["10.0.200.2/32", "10.1.0.0/16"]
      persistent_keepalive = 25
    }
    alice = {
      public_key  = "u8YbEh0ZrqqnMIUOJNfQkQ4gZB1mWGxG9vYQ7rHnGWg="
      allowed_ips = ["10.0.200.10/32"]
    }
  }
}

resource "vyos_static_route" "site_b" {
  prefix    = "10.1.0.0/16"
  interface = { (vyos_interface_wireguard.vpn.name) = {} }
}
