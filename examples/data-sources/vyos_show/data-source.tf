check "vrrp" {
  data "vyos_show" "vrrp" {
    path     = ["vrrp"]
    wait_for = "LAN\\s+eth1\\s+10\\s+(MASTER|BACKUP)"
    timeout  = "30s"
  }

  assert {
    condition     = strcontains(data.vyos_show.vrrp.output, "MASTER")
    error_message = "This router is not the VRRP master."
  }
}
