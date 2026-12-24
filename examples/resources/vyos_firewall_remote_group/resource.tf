# The router downloads the list at regular intervals.
resource "vyos_firewall_remote_group" "blocklist" {
  name        = "BLOCKLIST"
  description = "Known attackers"
  url         = "https://lists.example.com/blocklist.txt"
}

resource "vyos_firewall_ipv4_input" "main" {
  default_action = "accept"
  rules = {
    10 = { action = "drop", source_group_remote_group = vyos_firewall_remote_group.blocklist.name }
  }
}
