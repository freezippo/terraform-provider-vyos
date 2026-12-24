# Layer 4 load balancing with keepalived.
resource "vyos_virtual_server" "dns" {
  name       = "dns"
  address    = "10.0.0.53"
  port       = 53
  protocol   = "udp"
  algorithm  = "round-robin"
  delay_loop = 10

  real_servers = {
    "10.0.10.53" = { port = 53 }
    "10.0.10.54" = { port = 53 }
  }
}
