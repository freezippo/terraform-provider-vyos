resource "vyos_segment_routing" "core" {
  interfaces = { eth2 = { srv6 = {} } }

  srv6_locators = {
    # The prefix length is block_len + node_len. The default is 40 + 24.
    main = { prefix = "2001:db8:1:1::/64" }
    usid = { prefix = "2001:db8:2::/48", block_len = 32, node_len = 16, behavior_usid = true }
  }

  srv6_encapsulation_source_address = "2001:db8:ffff::1"
}
