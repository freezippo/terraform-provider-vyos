resource "vyos_monitoring_blackbox_exporter" "main" {
  listen_addresses = ["10.0.0.1"]

  icmp_modules = {
    ping4 = { preferred_ip_protocol = "ipv4", timeout = 3 }
  }
  dns_modules = {
    website = { query_name = "www.example.com", query_type = "A" }
  }
}
