terraform {
  required_providers {
    vyos = { source = "freezippo/vyos" }
  }
}

provider "vyos" {
  url          = "https://10.0.0.1"
  ca_cert_file = "router-ca.pem"
}

variable "wireguard_private_key" {
  description = "Private key of the router. Make it with: wg genkey"
  type        = string
  sensitive   = true
}

# The public key of each user. The user makes the key pair, and the private key stays on the device.
variable "users" {
  type = map(object({ number = number, public_key = string }))
  default = {
    alice = { number = 10, public_key = "u8YbEh0ZrqqnMIUOJNfQkQ4gZB1mWGxG9vYQ7rHnGWg=" }
    bob   = { number = 11, public_key = "eXaLw0zJHmEjzD5s0bVYeA4HfS3pT2x2WIbdJhKq5E4=" }
  }
}

resource "vyos_interface_wireguard" "users" {
  name        = "wg0"
  description = "Remote users"
  addresses   = ["10.0.200.1/24"]
  port        = 51820
  private_key = var.wireguard_private_key

  peers = {
    for name, user in var.users : name => {
      public_key  = user.public_key
      allowed_ips = ["10.0.200.${user.number}/32"]
    }
  }
}

resource "vyos_firewall_ipv4_input" "main" {
  default_action = "drop"
  rules = {
    10 = { action = "accept", states = ["established", "related"] }
    20 = { action = "accept", protocol = "tcp", destination_port = "22,443", source_address = "10.0.0.0/24" }
    30 = { action = "accept", protocol = "udp", destination_port = "51820", description = "WireGuard" }
    40 = { action = "accept", protocol = "tcp_udp", destination_port = "53", inbound_interface_name = vyos_interface_wireguard.users.name }
  }
}

resource "vyos_firewall_ipv4_forward" "main" {
  default_action = "drop"
  rules = {
    10 = { action = "accept", states = ["established", "related"] }
    20 = { action = "accept", inbound_interface_name = "eth1" }
    30 = {
      description            = "Remote users can use only the web servers"
      action                 = "accept"
      protocol               = "tcp"
      inbound_interface_name = vyos_interface_wireguard.users.name
      destination_address    = "10.0.0.80-10.0.0.89"
      destination_port       = "80,443"
    }
  }
}
