check "bgp" {
  data "vyos_bgp_neighbors" "current" {
    wait_for_established = ["10.0.255.2"]
    timeout              = "2m"
  }

  assert {
    condition     = data.vyos_bgp_neighbors.current.neighbors["10.0.255.2"].address_families["ipv4Unicast"].accepted_prefixes > 0
    error_message = "The BGP session is established, but the router accepted no prefix."
  }
}
