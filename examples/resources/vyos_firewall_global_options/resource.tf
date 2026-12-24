resource "vyos_firewall_global_options" "main" {
  all_ping                        = "enable"
  broadcast_ping                  = "disable"
  receive_redirects               = "disable"
  send_redirects                  = "disable"
  source_validation               = "loose"
  syn_cookies                     = "enable"
  state_policy_established_action = "accept"
  state_policy_related_action     = "accept"
  state_policy_invalid_action     = "drop"
}
