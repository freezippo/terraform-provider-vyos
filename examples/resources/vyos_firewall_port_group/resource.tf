resource "vyos_firewall_port_group" "web" {
  name  = "WEB"
  ports = ["80", "443", "8000-8010"]
}
