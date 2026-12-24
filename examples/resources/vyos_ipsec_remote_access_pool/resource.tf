resource "vyos_ipsec_remote_access_pool" "users" {
  name         = "USERS"
  prefix       = "10.0.220.0/24"
  name_servers = ["10.0.0.1"]
}
