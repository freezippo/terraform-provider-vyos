# A different team manages the VLANs of this router. Read them, but do not change them.
data "vyos_config" "vlans" {
  path = ["interfaces", "ethernet", "eth1", "vif"]
}

locals {
  # The result is sensitive, because a configuration can contain secrets. VLAN numbers are not secret.
  vlans = nonsensitive(jsondecode(data.vyos_config.vlans.config))
}

resource "vyos_firewall_interface_group" "vlans" {
  name       = "VLANS"
  interfaces = data.vyos_config.vlans.exists ? [for id in keys(local.vlans) : "eth1.${id}"] : ["eth1"]
}
