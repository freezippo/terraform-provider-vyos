resource "vyos_static_arp" "lan" {
  interface = "eth1"
  addresses = {
    "10.0.0.20" = { mac = "02:00:00:00:00:20", description = "Printer" }
  }
}
