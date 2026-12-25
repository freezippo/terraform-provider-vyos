---
page_title: "Remote access VPN"
---

# Remote access VPN

This guide gives remote users access to the office with WireGuard. The users can reach only the web servers.

## Which VPN to use

| VPN | Clients | Authentication | Resource |
|---|---|---|---|
| WireGuard | An app for all systems | A key for each device | [`vyos_interface_wireguard`](../resources/interface_wireguard.md) (this guide) |
| IKEv2 | Built into Windows, macOS, iOS and Android | Password, certificate or RADIUS | [`vyos_ipsec_remote_access_connection`](../resources/ipsec_remote_access_connection.md) |
| OpenConnect | OpenConnect or Cisco AnyConnect | Password, one-time password or RADIUS | [`vyos_openconnect`](../resources/openconnect.md) |
| OpenVPN | An app for all systems | Certificate | [`vyos_interface_openvpn`](../resources/interface_openvpn.md) |
| SSTP | Built into Windows | Password or RADIUS | [`vyos_sstp`](../resources/sstp.md) |
| L2TP | Old devices only | Password or RADIUS | [`vyos_l2tp`](../resources/l2tp.md) |

If you have no special condition, use WireGuard. If the users must use a password from a central directory, use IKEv2 or OpenConnect with RADIUS.

## Before you start

Make the key of the router:

```bash
export TF_VAR_wireguard_private_key="$(wg genkey)"
echo "$TF_VAR_wireguard_private_key" | wg pubkey # the public key for the clients
```

Each user makes a key pair on the device and gives you only the public key. The private key never leaves the device, and it is not in the state.

## Configuration

<!-- file: examples/guides/remote-access-vpn/main.tf -->
```hcl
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
```

If the router already has an input chain or a forward chain, add the WireGuard rules to the existing resource. A router has only one resource for each chain.

## Configuration of a client

```ini
[Interface]
PrivateKey = <the private key of the user>
Address = 10.0.200.10/32
DNS = 10.0.200.1

[Peer]
PublicKey = <the public key of the router>
Endpoint = vpn.example.com:51820
AllowedIPs = 10.0.0.0/24, 10.0.200.1/32
PersistentKeepalive = 25
```

- With `AllowedIPs = 0.0.0.0/0`, the client sends all traffic through the VPN. Then also add a source NAT rule for `10.0.200.0/24`, and accept this traffic to the WAN port in the forward chain.
- For DNS through the VPN, add `10.0.200.1` to `listen_addresses` and `10.0.200.0/24` to `allow_from` of [`vyos_dns_forwarding`](../resources/dns_forwarding.md).

## Add and remove users

Add a line in `users` and run `tofu apply`. To stop the access of a user, remove the line. The other users keep their connection.

## Examine the result

```text
show interfaces wireguard wg0
```

`latest handshake` shows if the client has a connection.
