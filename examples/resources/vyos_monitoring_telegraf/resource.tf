resource "vyos_monitoring_telegraf" "main" {
  influxdb = {
    url                         = "https://influx.example.com"
    port                        = 8086
    bucket                      = "routers"
    authentication_organization = "example"
    authentication_token        = var.influxdb_token
  }
}
