terraform {
  required_providers {
    vyos = { source = "freezippo/vyos" }
  }
}

provider "vyos" {
  url          = "https://10.0.0.1"
  ca_cert_file = "router-ca.pem"
}

variable "bgp_password" {
  description = "BGP password for the upstream providers"
  type        = string
  sensitive   = true
}

locals {
  asn    = 65000
  prefix = "203.0.113.0/24"
  upstreams = {
    "198.51.100.1" = { as = 65001, name = "Provider A", preference = 200 }
    "192.0.2.1"    = { as = 65002, name = "Provider B", preference = 100 }
  }
}

# Drop the traffic to addresses of the prefix that are not in use.
resource "vyos_static_route" "own" {
  prefix    = local.prefix
  blackhole = {}
}

resource "vyos_prefix_list" "own" {
  name = "OWN"
  rule = { 10 = { action = "permit", prefix = local.prefix } }
}

resource "vyos_prefix_list" "bogons" {
  name        = "BOGONS"
  description = "Prefixes that must not come from the internet"
  rule = {
    10 = { action = "permit", prefix = "0.0.0.0/8", le = 32 }
    20 = { action = "permit", prefix = "10.0.0.0/8", le = 32 }
    30 = { action = "permit", prefix = "127.0.0.0/8", le = 32 }
    40 = { action = "permit", prefix = "172.16.0.0/12", le = 32 }
    50 = { action = "permit", prefix = "192.168.0.0/16", le = 32 }
    60 = { action = "permit", prefix = local.prefix, le = 32 }
    70 = { action = "permit", prefix = "0.0.0.0/0", ge = 25 }
  }
}

resource "vyos_rpki" "main" {
  cache = { "10.0.0.30" = { port = 3323, preference = 1 } }
}

resource "vyos_route_map" "import" {
  for_each = local.upstreams

  name        = "IMPORT-AS${each.value.as}"
  description = "Routes from ${each.value.name}"
  rule = {
    10 = { action = "deny", match_ip_address_prefix_list = vyos_prefix_list.bogons.name }
    20 = { action = "deny", match_rpki = "invalid" }
    30 = { action = "permit", set_local_preference = each.value.preference }
  }
}

resource "vyos_route_map" "export" {
  name        = "EXPORT"
  description = "Announce only our own prefix"
  rule = {
    10 = { action = "permit", match_ip_address_prefix_list = vyos_prefix_list.own.name }
    20 = { action = "deny" }
  }
}

resource "vyos_bgp" "main" {
  system_as            = local.asn
  parameters_router_id = "10.255.255.1"
  ipv4_unicast         = { network = { (local.prefix) = {} } }
  depends_on           = [vyos_static_route.own]
}

resource "vyos_bgp_neighbor" "upstream" {
  for_each = local.upstreams

  address     = each.key
  description = each.value.name
  remote_as   = each.value.as
  password    = var.bgp_password

  ipv4_unicast = {
    route_map_import             = vyos_route_map.import[each.key].name
    route_map_export             = vyos_route_map.export.name
    soft_reconfiguration_inbound = true
    maximum_prefix               = 1100000
  }

  depends_on = [vyos_bgp.main]
}
