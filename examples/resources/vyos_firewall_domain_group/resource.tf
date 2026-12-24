# The router resolves the names again at regular intervals.
resource "vyos_firewall_domain_group" "updates" {
  name      = "UPDATES"
  addresses = ["deb.debian.org", "security.debian.org"]
}
