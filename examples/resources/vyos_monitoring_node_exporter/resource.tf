resource "vyos_monitoring_node_exporter" "main" {
  listen_addresses = ["10.0.0.1"]
  port             = 9100
}
