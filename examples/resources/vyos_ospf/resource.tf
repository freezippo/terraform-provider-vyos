resource "vyos_ospf" "main" {
  parameters_router_id = "10.255.255.1"

  areas = {
    "0" = {}
    "1" = { area_type_stub = { no_summary = true } }
  }

  interfaces = {
    eth1 = { area = "0", passive = {} } # announce the network, but make no adjacency
    eth2 = {
      area                    = "0"
      cost                    = 10
      network                 = "point-to-point"
      authentication_md5_keys = { "1" = { md5_key = var.ospf_key } }
    }
  }

  default_information_originate = { metric = 10 }
  redistribute_static           = { metric_type = 1 }
}
