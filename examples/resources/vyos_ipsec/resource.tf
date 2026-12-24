# Settings for all IPsec connections. A route-based VPN needs the first one.
resource "vyos_ipsec" "main" {
  options_disable_route_autoinstall = true
  log_level                         = 1
  log_subsystems                    = ["ike", "cfg"]
}
