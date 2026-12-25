data "vyos_system_info" "router" {
  timeout = "5m" # a new router can still start

  lifecycle {
    postcondition {
      condition     = self.release_train == "circinus"
      error_message = "This configuration is for VyOS 1.5, and the router has ${self.version}."
    }
  }
}

output "inventory" {
  value = {
    name    = data.vyos_system_info.router.host_name
    version = data.vyos_system_info.router.version
    model   = data.vyos_system_info.router.hardware_model
    serial  = data.vyos_system_info.router.serial_number
  }
}
