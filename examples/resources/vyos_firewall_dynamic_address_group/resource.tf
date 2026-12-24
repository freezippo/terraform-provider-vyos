# Port knocking: a connection to port 2222 opens SSH for 5 minutes.
resource "vyos_firewall_dynamic_address_group" "knock" {
  name        = "KNOCK"
  description = "The firewall fills this group"
}

resource "vyos_firewall_ipv4_input" "main" {
  default_action = "accept"
  rules = {
    10 = {
      action                                            = "drop"
      protocol                                          = "tcp"
      destination_port                                  = "2222"
      add_address_to_group_source_address_address_group = vyos_firewall_dynamic_address_group.knock.name
      add_address_to_group_source_address_timeout       = "5m"
    }
    20 = {
      action                             = "accept"
      protocol                           = "tcp"
      destination_port                   = "22"
      source_group_dynamic_address_group = vyos_firewall_dynamic_address_group.knock.name
    }
    30 = { action = "drop", protocol = "tcp", destination_port = "22" }
  }
}
