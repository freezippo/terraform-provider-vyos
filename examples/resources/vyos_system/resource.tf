resource "vyos_system" "main" {
  host_name     = "router1"
  domain_name   = "example.com"
  domain_search = ["example.com", "lab.example.com"]
  name_servers  = ["10.0.0.53", "9.9.9.9"]
  time_zone     = "Europe/Berlin"

  static_host_mapping = {
    "nas.example.com" = { addresses = ["10.0.0.40"], aliases = ["nas"] }
  }
}
