resource "vyos_firewall_mac_group" "admins" {
  name          = "ADMINS"
  mac_addresses = ["02:00:00:00:00:10", "02:00:00:00:00:11"]
}
