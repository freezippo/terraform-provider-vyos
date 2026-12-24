resource "vyos_system_option" "main" {
  reboot_on_upgrade_failure = 5
  reboot_on_panic           = true
  performance_profiles      = ["virtual-guest", "network-throughput"]
  time_format               = "24-hour"
}
