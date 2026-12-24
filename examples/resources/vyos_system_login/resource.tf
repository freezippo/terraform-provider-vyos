resource "vyos_system_login" "main" {
  banner_pre_login = "Authorized access only"
  timeout          = 1800

  radius_server = {
    "10.0.0.60" = { key = var.radius_key, timeout = 2 }
  }
  radius_source_addresses = ["10.0.0.1"]
}
