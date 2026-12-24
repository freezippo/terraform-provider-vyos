# The upload uses a shaper with CAKE. The limiter controls the download.
resource "vyos_qos_policy_cake" "upload" {
  name      = "UPLOAD"
  bandwidth = "40mbit"
}

resource "vyos_qos_policy_limiter" "download" {
  name              = "DOWNLOAD"
  default_bandwidth = "200mbit"
}

resource "vyos_qos_interface" "wan" {
  name    = "eth0"
  egress  = vyos_qos_policy_cake.upload.name
  ingress = vyos_qos_policy_limiter.download.name
}
