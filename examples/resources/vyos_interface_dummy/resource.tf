# A stable address that does not depend on a physical port, for example for BGP or for services.
resource "vyos_interface_dummy" "services" {
  name        = "dum0"
  description = "Service addresses"
  addresses   = ["10.255.0.1/32", "2001:db8:ffff::1/128"]
}
