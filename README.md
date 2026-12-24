# VyOS provider for OpenTofu

This provider configures VyOS 1.5 routers through the HTTPS API. It is for local use only.

## Start

1. Build and install the provider. See [development.md](docs/development.md).
2. Set the API key: `export VYOS_API_KEY=<key>`.
3. Write a configuration, run `tofu plan`, examine the plan, then run `tofu apply`.

## Example

```hcl
terraform {
  required_providers {
    vyos = { source = "local/vyos" }
  }
}

provider "vyos" {
  url          = "https://192.0.2.10"
  ca_cert_file = "router.pem"
}

resource "vyos_interface_ethernet" "lan" {
  name      = "eth1"
  addresses = ["198.51.100.1/25"]
  vif = {
    "10" = { addresses = ["198.51.100.129/25"], description = "Servers" }
  }
}

resource "vyos_dhcp_server_network" "lan" {
  name = "lan"
  subnet = {
    "198.51.100.0/25" = {
      subnet_id             = 1
      option_default_router = "198.51.100.1"
      option_name_servers   = ["198.51.100.1"]
      range                 = { main = { start = "198.51.100.50", stop = "198.51.100.99" } }
    }
  }
  depends_on = [vyos_interface_ethernet.lan]
}

resource "vyos_static_route" "blocked" {
  prefix    = "203.0.113.0/24"
  blackhole = {}
}

resource "vyos_bgp" "main" {
  system_as    = 65000
  ipv4_unicast = { redistribute_connected = {} }
}

resource "vyos_bgp_neighbor" "upstream" {
  address      = "192.0.2.1"
  remote_as    = "65001"
  ipv4_unicast = {}
  depends_on   = [vyos_bgp.main]
}

resource "vyos_ntp" "main" {
  server = { "192.0.2.5" = {} }
}

resource "vyos_config" "lldp" {
  path   = ["service", "lldp"]
  config = jsonencode({ interface = { eth1 = {} } })
}
```

## Resources

Each document contains the attributes and the import ID.

- [`vyos_interface_dummy`](docs/resources/vyos_interface_dummy.md)
- [`vyos_interface_loopback`](docs/resources/vyos_interface_loopback.md)
- [`vyos_interface_ethernet`](docs/resources/vyos_interface_ethernet.md)
- [`vyos_interface_bonding`](docs/resources/vyos_interface_bonding.md)
- [`vyos_static_route`](docs/resources/vyos_static_route.md)
- [`vyos_static_route6`](docs/resources/vyos_static_route6.md)
- [`vyos_dhcp_server_network`](docs/resources/vyos_dhcp_server_network.md)
- [`vyos_dns_forwarding`](docs/resources/vyos_dns_forwarding.md)
- [`vyos_vrrp_group`](docs/resources/vyos_vrrp_group.md)
- [`vyos_prefix_list`](docs/resources/vyos_prefix_list.md)
- [`vyos_prefix_list6`](docs/resources/vyos_prefix_list6.md)
- [`vyos_route_map`](docs/resources/vyos_route_map.md)
- [`vyos_bgp`](docs/resources/vyos_bgp.md)
- [`vyos_bgp_neighbor`](docs/resources/vyos_bgp_neighbor.md)
- [`vyos_ipsec_ike_group`](docs/resources/vyos_ipsec_ike_group.md)
- [`vyos_ipsec_esp_group`](docs/resources/vyos_ipsec_esp_group.md)
- [`vyos_ipsec_psk`](docs/resources/vyos_ipsec_psk.md)
- [`vyos_ipsec_site_to_site_peer`](docs/resources/vyos_ipsec_site_to_site_peer.md)
- [`vyos_access_list`](docs/resources/vyos_access_list.md)
- [`vyos_access_list6`](docs/resources/vyos_access_list6.md)
- [`vyos_firewall_address_group`](docs/resources/vyos_firewall_address_group.md)
- [`vyos_firewall_network_group`](docs/resources/vyos_firewall_network_group.md)
- [`vyos_firewall_port_group`](docs/resources/vyos_firewall_port_group.md)
- [`vyos_firewall_domain_group`](docs/resources/vyos_firewall_domain_group.md)
- [`vyos_firewall_mac_group`](docs/resources/vyos_firewall_mac_group.md)
- [`vyos_firewall_interface_group`](docs/resources/vyos_firewall_interface_group.md)
- [`vyos_nat_source_rule`](docs/resources/vyos_nat_source_rule.md)
- [`vyos_nat_destination_rule`](docs/resources/vyos_nat_destination_rule.md)
- [`vyos_nat_static_rule`](docs/resources/vyos_nat_static_rule.md)
- [`vyos_monitoring_telegraf`](docs/resources/vyos_monitoring_telegraf.md)
- [`vyos_monitoring_node_exporter`](docs/resources/vyos_monitoring_node_exporter.md)
- [`vyos_monitoring_frr_exporter`](docs/resources/vyos_monitoring_frr_exporter.md)
- [`vyos_monitoring_blackbox_exporter`](docs/resources/vyos_monitoring_blackbox_exporter.md)
- [`vyos_system`](docs/resources/vyos_system.md)
- [`vyos_system_login`](docs/resources/vyos_system_login.md)
- [`vyos_system_login_user`](docs/resources/vyos_system_login_user.md)
- [`vyos_system_syslog`](docs/resources/vyos_system_syslog.md)
- [`vyos_ntp`](docs/resources/vyos_ntp.md)
- [`vyos_ssh`](docs/resources/vyos_ssh.md)
- [`vyos_as_path_list`](docs/resources/vyos_as_path_list.md)
- [`vyos_community_list`](docs/resources/vyos_community_list.md)
- [`vyos_extcommunity_list`](docs/resources/vyos_extcommunity_list.md)
- [`vyos_large_community_list`](docs/resources/vyos_large_community_list.md)
- [`vyos_bfd_profile`](docs/resources/vyos_bfd_profile.md)
- [`vyos_bfd_peer`](docs/resources/vyos_bfd_peer.md)
- [`vyos_vrrp_sync_group`](docs/resources/vyos_vrrp_sync_group.md)
- [`vyos_config`](docs/development.md#use-vyos_config): all other paths

## Rules

- A resource does not change nodes that it does not know. It shows a warning. But the destroy operation removes the full path.
- If a path exists on the router, import it. A create operation does not change it.
- A new VyOS installation writes `offload` settings for each ethernet port. Thus import `vyos_interface_ethernet` first. Write the offload attributes in the configuration to keep them.
- A new VyOS installation also contains a host name, a user, `service ntp`, `service ssh` and `system syslog`. Import these resources first. For example, `tofu import vyos_system.main system`.
- `vyos_system` and `vyos_system_login` manage only their own attributes. The path `system` also contains the users and other parts, and the destroy operation does not remove them.
- Set `encrypted_password` for a user, not a plain password: VyOS changes a plain password during the commit. To make the value, use `openssl passwd -6`.
- Each NAT rule is one resource. The provider cannot see a rule that a person adds on the router. Leave space between the rule numbers, for example 100, 110, 120.
- Refer to a firewall group with `vyos_firewall_port_group.web.name`. VyOS rejects a rule if the group is absent, and rejects the removal of a group that is in use. To change the name of a group, a prefix list or a route map that is in use, set `lifecycle { create_before_destroy = true }` in it.
- VyOS 1.5 accepts only InfluxDB tokens with 88 characters that end with `==`. The organization name must have 3 to 51 characters, start with a letter, and must not contain a space or the digit 0.
- Write a reference or `depends_on` if VyOS needs a different resource first:

  | Resource | Needs |
  |---|---|
  | `vyos_dhcp_server_network` | An interface with an address in the subnet |
  | `vyos_dns_forwarding` | An interface with the listen address |
  | `vyos_bgp_neighbor` | `vyos_bgp` |
  | `vyos_ipsec_site_to_site_peer` | `vyos_ipsec_psk`, the IKE group and the ESP group |
  | `vyos_interface_bonding` | The members, without addresses |
  | `vyos_vrrp_sync_group` | The VRRP groups |
  | `vyos_bfd_peer` | The BFD profile |

**Warning:** OpenTofu ignores an unknown attribute name in a map entry or an object. See [development.md](docs/development.md#attributes-in-maps-and-objects). Examine the plan.

**Warning:** The destroy operation of `vyos_ssh` stops SSH access to the router. The destroy operation of `vyos_system_login_user` removes the account. Before you do this, make sure that you have a different access. To prevent a mistake, set `lifecycle { prevent_destroy = true }`.

**Warning:** The state contains secrets. Use [state encryption](https://opentofu.org/docs/language/state/encryption/).

**Warning:** The attributes agree with VyOS Stream 2026.03 (branch 1.5). An older 1.5 version does not know some of them, and rejects the commit. For example, Stream 1.5-2025-Q2 does not know `mac` of a dummy interface and `multi_hop_source_address` of a static route.

All router tests pass on VyOS Stream 2026.03. The tests used virtual machines, and did not examine the traffic. The LTS version was not tested. Test your configuration on your VyOS version before you use it in production.

## Why the provider does not use go-vyos

The VyOS documentation refers to [go-vyos](https://docs.vyos.io/en/rolling/automation/vyos-govyos.html), a Go library for the same API. It is a [project of one author](https://github.com/ganawaj/go-vyos), not of VyOS. We examined version v0.1.0 (November 2024, the only version). The provider has its own small client in `internal/client`, for these reasons:

| Subject | go-vyos v0.1.0 | This provider needs |
|---|---|---|
| Commit | `Set` and `Delete` are different requests, thus different commits | One commit with all `delete` and `set` commands. VyOS rejects many changes that come in two parts. |
| Path | One text, divided at each space | A list of items. A value can contain spaces, for example a description. |
| Rejected commit | The method gives no Go error. The caller must examine `Success`. | An error with the VyOS message, without the API key and other secrets |
| TLS | `Insecure()` only. `WithURL` and `WithToken` replace the HTTP client that the caller supplies, and its TLS settings. | A CA certificate file and a server name |
| Lost connection | No special function | The provider must know if VyOS possibly received the change. It then reads the router again. |

The library has functions that this provider does not need: `show`, `generate`, `reset`, restart and images. It has no types for the VyOS configuration, thus it does not replace the schema of this provider.
