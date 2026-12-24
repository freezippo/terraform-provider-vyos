resource "vyos_dhcp_server_network" "lan" {
  name          = "LAN"
  authoritative = true

  subnet = {
    "10.0.0.0/24" = {
      subnet_id             = 1
      lease                 = 86400
      option_default_router = "10.0.0.1"
      option_name_servers   = ["10.0.0.1"]
      option_domain_name    = "example.com"

      range = {
        main = { start = "10.0.0.100", stop = "10.0.0.199" }
      }
      static_mapping = {
        printer = { mac = "02:00:00:00:00:20", ip_address = "10.0.0.20" }
      }
    }
  }
}
