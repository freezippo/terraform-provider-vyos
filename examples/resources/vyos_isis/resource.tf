resource "vyos_isis" "core" {
  net   = "49.0001.0102.5525.5001.00"
  level = "level-2"

  interfaces = {
    dum0 = { passive = true }
    eth2 = { network_point_to_point = true, metric = 10, bfd = {} }
  }

  redistribute_ipv4_static_level_2 = { metric = 20 }
}
