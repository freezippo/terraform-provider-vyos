data "vyos_routes" "site_b" {
  prefix = "10.2.0.0/16"
}

locals {
  best = one([for r in data.vyos_routes.site_b.routes : r if r.selected])
}

check "route" {
  assert {
    condition     = try(local.best.protocol, "") == "bgp" && length([for n in try(local.best.next_hops, []) : n if n.active]) >= 1
    error_message = "The router has no BGP route to site B."
  }
}
