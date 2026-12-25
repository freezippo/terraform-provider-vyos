terraform {
  required_providers {
    vyos = { source = "freezippo/vyos" }
  }
}

variable "role" {
  description = "Role of this router: primary or secondary"
  type        = string
  validation {
    condition     = contains(["primary", "secondary"], var.role)
    error_message = "The role must be primary or secondary."
  }
}

locals {
  primary = var.role == "primary"
  # The last number of the addresses of this router and of the other router.
  me   = local.primary ? 2 : 3
  peer = local.primary ? 3 : 2
}

provider "vyos" {
  url          = "https://10.0.0.${local.me}"
  ca_cert_file = "router-ca.pem"
}

# Each router has its own addresses. The virtual addresses are in the VRRP groups.

resource "vyos_interface_ethernet" "wan" {
  name      = "eth0"
  addresses = ["203.0.113.${local.me}/24"]
}

resource "vyos_interface_ethernet" "lan" {
  name      = "eth1"
  addresses = ["10.0.0.${local.me}/24"]
}

resource "vyos_interface_ethernet" "sync" {
  name        = "eth2"
  description = "Direct link to the other router"
  addresses   = ["10.0.254.${local.me}/29"]
}

# VRRP

resource "vyos_vrrp_group" "wan" {
  name           = "WAN"
  interface      = vyos_interface_ethernet.wan.name
  vrid           = 20
  priority       = local.primary ? 200 : 100
  addresses      = { "203.0.113.4/24" = {} }
  peer_addresses = ["203.0.113.${local.peer}"]
}

resource "vyos_vrrp_group" "lan" {
  name           = "LAN"
  interface      = vyos_interface_ethernet.lan.name
  vrid           = 10
  priority       = local.primary ? 200 : 100
  addresses      = { "10.0.0.1/24" = {} }
  peer_addresses = ["10.0.0.${local.peer}"]
}

resource "vyos_vrrp_sync_group" "main" {
  name    = "MAIN"
  members = [vyos_vrrp_group.wan.name, vyos_vrrp_group.lan.name]
}

# The connections continue on the other router.

resource "vyos_conntrack_sync" "main" {
  failover_mechanism_vrrp_sync_group = vyos_vrrp_sync_group.main.name
  interfaces                         = { (vyos_interface_ethernet.sync.name) = { peer = "10.0.254.${local.peer}" } }
  accept_protocols                   = ["tcp", "udp", "icmp"]
  ignore_addresses                   = ["10.0.0.1", "10.0.0.2", "10.0.0.3", "203.0.113.2", "203.0.113.3", "203.0.113.4"]
}

# NAT uses the virtual address. Thus the connections do not change with the router.

resource "vyos_nat_source_rule" "internet" {
  rule                    = 100
  outbound_interface_name = vyos_interface_ethernet.wan.name
  source_address          = "10.0.0.0/24"
  translation_address     = "203.0.113.4"
}

# DHCP

resource "vyos_dhcp_server_network" "lan" {
  name = "LAN"
  subnet = {
    "10.0.0.0/24" = {
      subnet_id             = 1
      option_default_router = "10.0.0.1"
      option_name_servers   = ["9.9.9.9"]
      range                 = { main = { start = "10.0.0.100", stop = "10.0.0.199" } }
    }
  }
  depends_on = [vyos_interface_ethernet.lan]
}

resource "vyos_dhcp_server_high_availability" "main" {
  name           = "LAN"
  status         = var.role
  mode           = "active-passive"
  source_address = "10.0.254.${local.me}"
  remote         = "10.0.254.${local.peer}"
  depends_on     = [vyos_dhcp_server_network.lan, vyos_interface_ethernet.sync]
}
