# The internet provider gives the address of eth0 with DHCP.
data "vyos_interfaces" "current" {
  wait_for_address = ["eth0"]
  timeout          = "90s"
}

locals {
  wan_address = split("/", data.vyos_interfaces.current.interfaces["eth0"].addresses[0])[0]
}

output "wan_address" {
  value = local.wan_address
}

output "ports_without_link" {
  value = [for name, i in data.vyos_interfaces.current.interfaces : name if startswith(name, "eth") && i.enabled && !i.link_up]
}
