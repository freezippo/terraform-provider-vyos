resource "vyos_ssh" "main" {
  ports                           = ["22"]
  listen_addresses                = ["10.0.0.1"]
  disable_password_authentication = true
  dynamic_protection              = { threshold = 30, block_time = 600 }
}
