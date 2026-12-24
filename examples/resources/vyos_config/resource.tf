# LLDP has no typed resource.
resource "vyos_config" "lldp" {
  path = ["service", "lldp"]
  config = jsonencode({
    interface            = { eth1 = {}, eth2 = {} }
    "management-address" = "10.0.0.1"
  })
}
