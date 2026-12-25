terraform {
  required_providers {
    vyos = { source = "freezippo/vyos" }
  }
}

provider "vyos" {
  url          = "https://10.0.0.1"
  ca_cert_file = "router-ca.pem"
}

variable "psk" {
  description = "Pre-shared key. Make it with: openssl rand -base64 32"
  type        = string
  sensitive   = true
}

# Exchange the values of "local" and "remote" on the other router.
locals {
  local  = { address = "203.0.113.2", tunnel = "10.0.255.1/30" }
  remote = { address = "198.51.100.2", network = "10.1.0.0/16" }
}

resource "vyos_ipsec" "main" {
  options_disable_route_autoinstall = true # the routing table selects the traffic
}

resource "vyos_ipsec_ike_group" "main" {
  name                = "SITE"
  key_exchange        = "ikev2"
  lifetime            = 28800
  dead_peer_detection = { action = "restart", interval = 15 }
  proposal            = { 10 = { encryption = "aes256gcm128", hash = "sha256", dh_group = 19 } }
}

resource "vyos_ipsec_esp_group" "main" {
  name     = "SITE"
  lifetime = 3600
  pfs      = "dh-group19"
  proposal = { 10 = { encryption = "aes256gcm128", hash = "sha256" } }
}

resource "vyos_ipsec_psk" "site_b" {
  name   = "site-b"
  ids    = [local.local.address, local.remote.address]
  secret = var.psk
}

resource "vyos_interface_vti" "site_b" {
  name          = "vti1"
  description   = "Site B"
  addresses     = [local.local.tunnel]
  mtu           = 1400
  ip_adjust_mss = "clamp-mss-to-pmtu"
}

resource "vyos_ipsec_site_to_site_peer" "site_b" {
  name                     = "site-b"
  description              = "Site B"
  authentication_mode      = "pre-shared-secret"
  authentication_local_id  = local.local.address
  authentication_remote_id = local.remote.address
  connection_type          = "initiate" # "none" on the other router
  ike_group                = vyos_ipsec_ike_group.main.name
  local_address            = local.local.address
  remote_addresses         = [local.remote.address]
  vti_bind                 = vyos_interface_vti.site_b.name
  vti_esp_group            = vyos_ipsec_esp_group.main.name

  depends_on = [vyos_ipsec.main, vyos_ipsec_psk.site_b]
}

resource "vyos_static_route" "site_b" {
  prefix      = local.remote.network
  description = "Site B"
  interface   = { (vyos_interface_vti.site_b.name) = {} }
}

# Without this route, the traffic goes to the internet while the VPN is down.
resource "vyos_static_route" "private" {
  prefix    = "10.0.0.0/8"
  blackhole = { distance = 254 }
}
