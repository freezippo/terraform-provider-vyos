resource "vyos_firewall_ipv6_dynamic_address_group" "scanners" {
  name = "SCANNERS6"
}

# Block a source for 1 hour after a connection to the telnet port.
resource "vyos_firewall_ipv6_input" "main" {
  default_action = "accept"
  rules = {
    10 = { action = "drop", source_group_dynamic_address_group = vyos_firewall_ipv6_dynamic_address_group.scanners.name }
    20 = {
      action                                            = "drop"
      protocol                                          = "tcp"
      destination_port                                  = "23"
      add_address_to_group_source_address_address_group = vyos_firewall_ipv6_dynamic_address_group.scanners.name
      add_address_to_group_source_address_timeout       = "1h"
    }
  }
}
