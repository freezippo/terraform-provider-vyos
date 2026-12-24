resource "vyos_prefix_list" "own" {
  name = "OWN"
  rule = { 10 = { action = "permit", prefix = "203.0.113.0/24" } }
}

resource "vyos_route_map" "backup" {
  name        = "BACKUP-OUT"
  description = "Make the path through this provider longer"
  rule = {
    10 = {
      action                       = "permit"
      match_ip_address_prefix_list = vyos_prefix_list.own.name
      set_as_path_prepend          = "65000 65000 65000"
      set_community_add            = ["65001:80"]
    }
    100 = { action = "deny" }
  }
}
