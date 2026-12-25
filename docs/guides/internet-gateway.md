---
page_title: "Internet gateway"
---

# Internet gateway

This guide makes a complete office router:

- The WAN port gets its address with DHCP.
- The office network `10.0.0.0/24` and the guest network `10.0.20.0/24` (VLAN 20) get addresses and DNS from the router.
- The guests can use the internet, but not the office network.
- A web server in the office is available from the internet.
- The firewall drops all other traffic.

```text
            eth0 (DHCP)            eth1 10.0.0.1/24
 internet ------------- [ router ] ------------------ office
                                   \ eth1.20 10.0.20.1/24
                                    ----------------- guests
```

## Before you start

- Read [Safe changes](safe-changes.md). The firewall in this guide accepts the management traffic only from the port `eth1`.
- [Import](import-existing-router.md) `vyos_interface_ethernet.wan`, `vyos_interface_ethernet.lan` and `vyos_system.main`, because these paths exist on a new router. Keep the `offload_*` attributes that the plan shows.

## Configuration

<!-- file: examples/guides/internet-gateway/main.tf -->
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

variable "admin_password_hash" {
  description = "Password hash of the user admin. Make it with: openssl passwd -6"
  type        = string
  sensitive   = true
}

locals {
  wan = "eth0"
  lan = "eth1"
}

# Interfaces. Import them first, because VyOS makes them itself.

resource "vyos_interface_ethernet" "wan" {
  name        = local.wan
  description = "Internet"
  addresses   = ["dhcp"]
}

resource "vyos_interface_ethernet" "lan" {
  name        = local.lan
  description = "Office"
  addresses   = ["10.0.0.1/24"]
  vif = {
    "20" = { description = "Guests", addresses = ["10.0.20.1/24"] }
  }
}

# System

resource "vyos_system" "main" {
  host_name    = "gateway"
  domain_name  = "example.com"
  name_servers = ["9.9.9.9", "149.112.112.112"]
  time_zone    = "Europe/Berlin"
}

resource "vyos_system_login_user" "admin" {
  name               = "admin"
  encrypted_password = var.admin_password_hash
}

# DHCP and DNS

resource "vyos_dhcp_server_network" "office" {
  name          = "OFFICE"
  authoritative = true
  subnet = {
    "10.0.0.0/24" = {
      subnet_id             = 1
      option_default_router = "10.0.0.1"
      option_name_servers   = ["10.0.0.1"]
      range                 = { main = { start = "10.0.0.100", stop = "10.0.0.199" } }
      static_mapping        = { web = { mac = "02:00:00:00:00:80", ip_address = "10.0.0.80" } }
    }
  }
  depends_on = [vyos_interface_ethernet.lan]
}

resource "vyos_dhcp_server_network" "guests" {
  name = "GUESTS"
  subnet = {
    "10.0.20.0/24" = {
      subnet_id             = 20
      option_default_router = "10.0.20.1"
      option_name_servers   = ["10.0.20.1"]
      range                 = { main = { start = "10.0.20.100", stop = "10.0.20.199" } }
    }
  }
  depends_on = [vyos_interface_ethernet.lan]
}

resource "vyos_dns_forwarding" "main" {
  listen_addresses = ["10.0.0.1", "10.0.20.1"]
  allow_from       = ["10.0.0.0/24", "10.0.20.0/24"]
  name_server      = { "9.9.9.9" = {}, "149.112.112.112" = {} }
  depends_on       = [vyos_interface_ethernet.lan]
}

# NAT

resource "vyos_nat_source_rule" "internet" {
  rule                    = 100
  description             = "Office and guests to the internet"
  outbound_interface_name = vyos_interface_ethernet.wan.name
  source_address          = "10.0.0.0/16"
  translation_address     = "masquerade"
}

resource "vyos_nat_destination_rule" "web" {
  rule                   = 100
  description            = "Web server"
  inbound_interface_name = vyos_interface_ethernet.wan.name
  protocol               = "tcp"
  destination_port       = "443"
  translation_address    = "10.0.0.80"
}

# Firewall

resource "vyos_firewall_ipv4_input" "main" {
  default_action = "drop"
  rules = {
    10 = { action = "accept", states = ["established", "related"] }
    20 = { action = "drop", states = ["invalid"] }
    30 = { action = "accept", protocol = "icmp", icmp_type_name = "echo-request" }
    40 = {
      description            = "SSH and the HTTPS API from the office"
      action                 = "accept"
      protocol               = "tcp"
      destination_port       = "22,443"
      inbound_interface_name = vyos_interface_ethernet.lan.name
    }
    50 = {
      description             = "DNS and DHCP from the office and the guests"
      action                  = "accept"
      protocol                = "udp"
      destination_port        = "53,67"
      inbound_interface_group = vyos_firewall_interface_group.internal.name
    }
    60 = { action = "accept", protocol = "tcp", destination_port = "53", inbound_interface_group = vyos_firewall_interface_group.internal.name }
    70 = { action = "accept", protocol = "udp", source_port = "67", destination_port = "68", inbound_interface_name = vyos_interface_ethernet.wan.name }
  }
}

resource "vyos_firewall_interface_group" "internal" {
  name       = "INTERNAL"
  interfaces = [vyos_interface_ethernet.lan.name, "${vyos_interface_ethernet.lan.name}.20"]
}

resource "vyos_firewall_ipv4_forward" "main" {
  default_action = "drop"
  rules = {
    10 = { action = "accept", states = ["established", "related"] }
    20 = { action = "drop", states = ["invalid"] }
    30 = { action = "drop", description = "No access from the guests to the office", source_address = "10.0.20.0/24", destination_address = "10.0.0.0/24" }
    40 = { action = "accept", inbound_interface_group = vyos_firewall_interface_group.internal.name, outbound_interface_name = vyos_interface_ethernet.wan.name }
    50 = { action = "accept", description = "Web server", protocol = "tcp", destination_address = "10.0.0.80", destination_port = "443" }
  }
}
```

## How it operates

- The destination NAT changes the address before the forward chain. Thus rule 50 in the forward chain contains the internal address of the web server.
- Rule 40 of the input chain is the rule that keeps your access. All rules and `default_action` arrive in one commit, thus there is no moment without this rule.
- The two DHCP networks need the interface address in the subnet, but no attribute refers to it. This is the reason for `depends_on`.

## Examine the result

```text
show interfaces
show dhcp server leases
show nat source rules
show firewall ipv4 input filter
```

## Extensions

- If your provider uses PPPoE, add [`vyos_interface_pppoe`](../resources/interface_pppoe.md) and use `pppoe0` as the WAN interface.
- For IPv6, add [`vyos_firewall_ipv6_input`](../resources/firewall_ipv6_input.md) and [`vyos_firewall_ipv6_forward`](../resources/firewall_ipv6_forward.md). The IPv4 firewall does not protect IPv6.
- For a slow line, add [`vyos_qos_policy_cake`](../resources/qos_policy_cake.md).
- For more than three networks, a [zone firewall](zone-firewall.md) is easier to read.
