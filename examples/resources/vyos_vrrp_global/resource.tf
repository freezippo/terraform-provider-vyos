resource "vyos_vrrp_global" "main" {
  vrrp_global_parameters_version             = 3
  vrrp_global_parameters_startup_delay       = 30
  vrrp_global_parameters_garp_master_delay   = 5
  vrrp_global_parameters_garp_master_refresh = 60
}
