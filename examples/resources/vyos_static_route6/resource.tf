resource "vyos_static_route6" "default" {
  prefix = "::/0"
  next_hop = {
    # A link-local gateway needs an interface.
    "fe80::1" = { interface = "eth0" }
  }
}
