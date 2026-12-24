resource "vyos_firewall_address_group" "servers" {
  name        = "SERVERS"
  description = "Web and mail servers"
  addresses   = ["10.0.0.80", "10.0.0.25", "10.0.0.90-10.0.0.99"]

  # If you change the name, OpenTofu makes the new group before it removes the old group.
  lifecycle { create_before_destroy = true }
}
