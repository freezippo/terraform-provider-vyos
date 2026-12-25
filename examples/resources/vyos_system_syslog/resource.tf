resource "vyos_system_syslog" "main" {
  local_facility = {
    all    = { level = "info" }
    local7 = { level = "debug" }
  }

  remote = {
    "10.0.0.70" = {
      protocol = "tcp"
      port     = 514
      facility = { all = { level = "info" } } # "err" sends only the errors
    }
  }
}
