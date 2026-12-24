# RADIUS servers for the remote access connections with the client mode "eap-radius".
resource "vyos_ipsec_remote_access" "main" {
  radius_nas_identifier = "router1"
  radius_servers = {
    "10.0.0.60" = { key = var.radius_key }
    "10.0.0.61" = { key = var.radius_key }
  }
}
