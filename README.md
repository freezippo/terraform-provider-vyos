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

resource "vyos_firewall_ipv4_input" "main" {
  default_action = "drop"
  rules = {
    10 = { action = "accept", states = ["established", "related"] }
    20 = { action = "accept", protocol = "tcp", destination_port = "22,443", source_address = "192.0.2.0/24" }
  }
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
- [`vyos_system_option`](docs/resources/vyos_system_option.md)
- [`vyos_system_sysctl`](docs/resources/vyos_system_sysctl.md)
- [`vyos_system_conntrack`](docs/resources/vyos_system_conntrack.md)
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
- [`vyos_firewall_ipv4_ruleset`](docs/resources/vyos_firewall_ipv4_ruleset.md)
- [`vyos_firewall_ipv4_forward`](docs/resources/vyos_firewall_ipv4_forward.md)
- [`vyos_firewall_ipv4_input`](docs/resources/vyos_firewall_ipv4_input.md)
- [`vyos_firewall_ipv4_output`](docs/resources/vyos_firewall_ipv4_output.md)
- [`vyos_firewall_ipv6_ruleset`](docs/resources/vyos_firewall_ipv6_ruleset.md)
- [`vyos_firewall_ipv6_forward`](docs/resources/vyos_firewall_ipv6_forward.md)
- [`vyos_firewall_ipv6_input`](docs/resources/vyos_firewall_ipv6_input.md)
- [`vyos_firewall_ipv6_output`](docs/resources/vyos_firewall_ipv6_output.md)
- [`vyos_firewall_ipv6_address_group`](docs/resources/vyos_firewall_ipv6_address_group.md)
- [`vyos_firewall_ipv6_network_group`](docs/resources/vyos_firewall_ipv6_network_group.md)
- [`vyos_firewall_zones`](docs/resources/vyos_firewall_zones.md)
- [`vyos_firewall_global_options`](docs/resources/vyos_firewall_global_options.md)
- [`vyos_interface_wireguard`](docs/resources/vyos_interface_wireguard.md)
- [`vyos_interface_tunnel`](docs/resources/vyos_interface_tunnel.md)
- [`vyos_interface_vti`](docs/resources/vyos_interface_vti.md)
- [`vyos_interface_bridge`](docs/resources/vyos_interface_bridge.md)
- [`vyos_ipsec`](docs/resources/vyos_ipsec.md)
- [`vyos_vrf`](docs/resources/vyos_vrf.md)
- [`vyos_vrf_static_route`](docs/resources/vyos_vrf_static_route.md)
- [`vyos_vrf_static_route6`](docs/resources/vyos_vrf_static_route6.md)
- [`vyos_ospf`](docs/resources/vyos_ospf.md)
- [`vyos_ospfv3`](docs/resources/vyos_ospfv3.md)
- [`vyos_pki_ca`](docs/resources/vyos_pki_ca.md)
- [`vyos_pki_certificate`](docs/resources/vyos_pki_certificate.md)
- [`vyos_pki_key_pair`](docs/resources/vyos_pki_key_pair.md)
- [`vyos_pki_dh`](docs/resources/vyos_pki_dh.md)
- [`vyos_pki_openssh`](docs/resources/vyos_pki_openssh.md)
- [`vyos_dhcp_relay`](docs/resources/vyos_dhcp_relay.md)
- [`vyos_dhcpv6_relay`](docs/resources/vyos_dhcpv6_relay.md)
- [`vyos_firewall_bridge_forward`](docs/resources/vyos_firewall_bridge_forward.md)
- [`vyos_firewall_bridge_input`](docs/resources/vyos_firewall_bridge_input.md)
- [`vyos_firewall_bridge_output`](docs/resources/vyos_firewall_bridge_output.md)
- [`vyos_firewall_bridge_prerouting`](docs/resources/vyos_firewall_bridge_prerouting.md)
- [`vyos_firewall_bridge_ruleset`](docs/resources/vyos_firewall_bridge_ruleset.md)
- [`vyos_firewall_dynamic_address_group`](docs/resources/vyos_firewall_dynamic_address_group.md)
- [`vyos_firewall_flowtable`](docs/resources/vyos_firewall_flowtable.md)
- [`vyos_firewall_ipv4_output_raw`](docs/resources/vyos_firewall_ipv4_output_raw.md)
- [`vyos_firewall_ipv4_prerouting_raw`](docs/resources/vyos_firewall_ipv4_prerouting_raw.md)
- [`vyos_firewall_ipv6_dynamic_address_group`](docs/resources/vyos_firewall_ipv6_dynamic_address_group.md)
- [`vyos_firewall_ipv6_output_raw`](docs/resources/vyos_firewall_ipv6_output_raw.md)
- [`vyos_firewall_ipv6_prerouting_raw`](docs/resources/vyos_firewall_ipv6_prerouting_raw.md)
- [`vyos_firewall_remote_group`](docs/resources/vyos_firewall_remote_group.md)
- [`vyos_haproxy`](docs/resources/vyos_haproxy.md)
- [`vyos_interface_openvpn`](docs/resources/vyos_interface_openvpn.md)
- [`vyos_interface_pppoe`](docs/resources/vyos_interface_pppoe.md)
- [`vyos_interface_vxlan`](docs/resources/vyos_interface_vxlan.md)
- [`vyos_ipsec_remote_access`](docs/resources/vyos_ipsec_remote_access.md)
- [`vyos_ipsec_remote_access_connection`](docs/resources/vyos_ipsec_remote_access_connection.md)
- [`vyos_ipsec_remote_access_pool`](docs/resources/vyos_ipsec_remote_access_pool.md)
- [`vyos_isis`](docs/resources/vyos_isis.md)
- [`vyos_l2tp`](docs/resources/vyos_l2tp.md)
- [`vyos_mpls`](docs/resources/vyos_mpls.md)
- [`vyos_openconnect`](docs/resources/vyos_openconnect.md)
- [`vyos_pki_openvpn_shared_secret`](docs/resources/vyos_pki_openvpn_shared_secret.md)
- [`vyos_policy_local_route`](docs/resources/vyos_policy_local_route.md)
- [`vyos_policy_local_route6`](docs/resources/vyos_policy_local_route6.md)
- [`vyos_policy_route`](docs/resources/vyos_policy_route.md)
- [`vyos_policy_route6`](docs/resources/vyos_policy_route6.md)
- [`vyos_qos_interface`](docs/resources/vyos_qos_interface.md)
- [`vyos_qos_policy_cake`](docs/resources/vyos_qos_policy_cake.md)
- [`vyos_qos_policy_drop_tail`](docs/resources/vyos_qos_policy_drop_tail.md)
- [`vyos_qos_policy_fair_queue`](docs/resources/vyos_qos_policy_fair_queue.md)
- [`vyos_qos_policy_fq_codel`](docs/resources/vyos_qos_policy_fq_codel.md)
- [`vyos_qos_policy_limiter`](docs/resources/vyos_qos_policy_limiter.md)
- [`vyos_qos_policy_network_emulator`](docs/resources/vyos_qos_policy_network_emulator.md)
- [`vyos_qos_policy_priority_queue`](docs/resources/vyos_qos_policy_priority_queue.md)
- [`vyos_qos_policy_random_detect`](docs/resources/vyos_qos_policy_random_detect.md)
- [`vyos_qos_policy_rate_control`](docs/resources/vyos_qos_policy_rate_control.md)
- [`vyos_qos_policy_round_robin`](docs/resources/vyos_qos_policy_round_robin.md)
- [`vyos_qos_policy_shaper`](docs/resources/vyos_qos_policy_shaper.md)
- [`vyos_qos_policy_shaper_hfsc`](docs/resources/vyos_qos_policy_shaper_hfsc.md)
- [`vyos_qos_traffic_match_group`](docs/resources/vyos_qos_traffic_match_group.md)
- [`vyos_rpki`](docs/resources/vyos_rpki.md)
- [`vyos_snmp`](docs/resources/vyos_snmp.md)
- [`vyos_sstp`](docs/resources/vyos_sstp.md)
- [`vyos_vrf_bgp`](docs/resources/vyos_vrf_bgp.md)
- [`vyos_vrf_bgp_neighbor`](docs/resources/vyos_vrf_bgp_neighbor.md)
- [`vyos_vrf_isis`](docs/resources/vyos_vrf_isis.md)
- [`vyos_vrf_ospf`](docs/resources/vyos_vrf_ospf.md)
- [`vyos_vrf_ospfv3`](docs/resources/vyos_vrf_ospfv3.md)
- [`vyos_wan_load_balancing`](docs/resources/vyos_wan_load_balancing.md)
- [`vyos_config_sync`](docs/resources/vyos_config_sync.md)
- [`vyos_conntrack_sync`](docs/resources/vyos_conntrack_sync.md)
- [`vyos_dhcp_server_high_availability`](docs/resources/vyos_dhcp_server_high_availability.md)
- [`vyos_failover_route`](docs/resources/vyos_failover_route.md)
- [`vyos_interface_pseudo_ethernet`](docs/resources/vyos_interface_pseudo_ethernet.md)
- [`vyos_segment_routing`](docs/resources/vyos_segment_routing.md)
- [`vyos_static_arp`](docs/resources/vyos_static_arp.md)
- [`vyos_static_table`](docs/resources/vyos_static_table.md)
- [`vyos_virtual_ethernets`](docs/resources/vyos_virtual_ethernets.md)
- [`vyos_virtual_server`](docs/resources/vyos_virtual_server.md)
- [`vyos_vrrp_global`](docs/resources/vyos_vrrp_global.md)
- [`vyos_config`](docs/development.md#use-vyos_config): all other paths

## Rules

- A resource does not change nodes that it does not know. It shows a warning. But the destroy operation removes the full path.
- If a path exists on the router, import it. A create operation does not change it.
- A new VyOS installation writes `offload` settings for each ethernet port. Thus import `vyos_interface_ethernet` first. Write the offload attributes in the configuration to keep them.
- A new VyOS installation also contains a host name, a user, `service ntp` and `system syslog`. Import these resources first. For example, `tofu import vyos_system.main system`.
- A new VyOS installation contains `system option reboot-on-upgrade-failure`. Import `vyos_system_option` with the ID `system option`.
- If you remove a parameter from `vyos_system_sysctl`, the kernel keeps the last value until the subsequent reboot. If the kernel rejects a value, VyOS gives no error. Examine the value on the router.
- The `kernel_*` attributes of `vyos_system_option`, other than `kernel_debug_wireguard`, change the boot parameters. A reboot is necessary before they have an effect.
- In `performance_profiles`, the sequence is important: VyOS applies the profiles one after the other.
- `vyos_system` and `vyos_system_login` manage only their own attributes. The path `system` also contains the users and other parts, and the destroy operation does not remove them.
- Set `encrypted_password` for a user, not a plain password: VyOS changes a plain password during the commit. To make the value, use `openssl passwd -6` (OpenSSL 1.1.1 or later, not the `openssl` of macOS). VyOS Stream 2026.03 rejects yescrypt hashes (`$y$`).
- VyOS does not accept a line break in a value. For a banner with two lines, write `\\n` in the text, for example `"line 1\\nline 2"`.
- Each NAT rule is one resource. The provider cannot see a rule that a person adds on the router. Leave space between the rule numbers, for example 100, 110, 120.
- One firewall resource contains all rules of a chain or a ruleset. VyOS gets the rules and `default_action` in one commit. If a person adds a rule on the router, the next plan removes it.
- `vyos_ipsec` contains only the general IPsec options. The groups, keys and peers are different resources. For a peer with `vti_bind`, set `options_disable_route_autoinstall = true` in `vyos_ipsec`.
- To make a WireGuard key, use `wg genkey`. The provider does not make keys.
- VyOS cannot change `table` of a VRF. Remove the VRF and make it again. For the protocols in a VRF, use the `vyos_vrf_*` resources. For a protocol that has no resource, use `vyos_config`.
- For OSPF, use `networks` in an area or `area` in an interface. VyOS rejects a configuration that contains the two.
- A PKI value is the text between the `BEGIN` and `END` lines of a PEM file, without line breaks. For a file with one certificate, use `replace(file("ca.pem"), "/-----[^-]+-----|\\s/", "")`. The file must not contain text outside of the `BEGIN` and `END` lines.
- A private key for `vyos_pki_certificate`, `vyos_pki_ca` or `vyos_pki_key_pair` must have the PKCS#8 format (`BEGIN PRIVATE KEY`). VyOS rejects `BEGIN RSA PRIVATE KEY`. To change the format, use `openssl pkcs8 -topk8 -nocrypt`. For a key from the `tls` provider, use `private_key_pem_pkcs8`.
- `vyos_firewall_zones` contains all zones, because two zones can refer to each other. Write the name of the other zone as text. The import ID is `firewall`.
- `vyos_vrf_bgp` does not manage `rd`, `route-target`, the VPN import and export, and EVPN. The destroy operation removes them.
- Use a different name for each QoS policy, also if the types are different. VyOS finds a conflict only when `vyos_qos_interface` exists.
- `vyos_virtual_ethernets` contains all virtual Ethernet interfaces, because the two ends of a pair refer to each other. Write `peer_name` as text. The import ID is `interfaces`.
- For a policy route with `set_table`, put the routes in `vyos_static_table`.
- In `vyos_segment_routing`, the prefix length of a locator must be `block_len` + `node_len`. The default is 40 + 24, thus `/64`. The format `usid-f3216` needs 32 + 16. The provider gives an error for an incorrect length: VyOS accepts it, but then rejects each subsequent commit that changes the routing.
- `vyos_config_sync` makes VyOS send the selected sections to a secondary router. Before you use it, read these rules:
  - VyOS sends the sections only after a commit that changes one of them. The creation of the resource does not send the existing configuration.
  - `mode = "load"` replaces the sections on the secondary router. `mode = "set"` only adds: a firewall rule that you remove on the primary router stays on the secondary router.
  - An empty section, for example `section_interfaces = {}`, synchronizes all of that section. The provider rejects this for `section_service` and `section_system`, because they contain the API keys and the users. Do not synchronize `interfaces` if the two routers have different addresses.
  - VyOS does not save the configuration on the secondary router. After a reboot, that router has its old configuration.
  - OpenTofu shows no error if the synchronization fails, and the log of the primary router does not show a rejected commit. Examine the configuration of the secondary router.
  - Do not manage the same sections of the secondary router with OpenTofu.
  - If the secondary router does not reply, each commit that changes a section can wait for `secondary_timeout` (60 seconds by default). Keep the value below 100, because the provider waits 120 seconds for a reply.

  **Warning:** VyOS does not examine the certificate of the secondary router. The request contains the API key and the sections, also the private keys in `section_pki` and `section_vpn`. Use a dedicated link or a VPN between the routers, and a different API key for this function.
- `vyos_vrrp_global` with `disable = true` stops all VRRP groups and virtual servers. The destroy operation starts them again, and the router can then take the virtual addresses.
- `vyos_failover_route` has the metric 1 by default. A route to `0.0.0.0/0` thus has priority over other default routes, and can change the path of the management traffic.
- VyOS does not change the pairs of existing virtual Ethernet interfaces. To connect them differently, use new names, or remove the pairs, apply, and add them again. If a virtual Ethernet interface is a bridge member, remove it from the bridge and apply before you remove the pair. Use names with the same number of digits: VyOS rejects the removal of `veth1` if `veth10` exists.
- VyOS 2026.03 does not remove the last static ARP entries from the kernel when you destroy `vyos_static_arp`. They stay until a reboot, or until you remove them with `ip neigh del`.
- VyOS does not move an existing pseudo-Ethernet interface if you change `source_interface`. Use a new name.
- `vyos_haproxy` contains all backends and services, and `vyos_wan_load_balancing` contains all health checks and rules, because VyOS examines them together. Write the names of the backends as text.
- `vyos_snmp` accepts only encrypted SNMPv3 passwords, because VyOS changes a plain password during the commit. **Caution:** The names in `communities` are secrets, but they are map keys. OpenTofu shows them in the plan. For a secret access, use SNMPv3.
- For VPN users, `authentication_local_users` contains the passwords. They are sensitive in the plan, but the state contains them.
- `shared_secret_key`, `tls_auth_key` and `tls_crypt_key` of `vyos_interface_openvpn` are names of `vyos_pki_openvpn_shared_secret` resources, not keys.
- Refer to a firewall group with `vyos_firewall_port_group.web.name`. VyOS rejects a rule if the group is absent, and rejects the removal of a group that is in use. To change the name of a group, a ruleset, a prefix list or a route map that is in use, set `lifecycle { create_before_destroy = true }` in it.
- VyOS 1.5 accepts only InfluxDB tokens with 88 characters that end with `==`. The organization name must have 3 to 51 characters, start with a letter, and must not contain a space or the digit 0.
- To remove a VRRP group that is a member of a sync group, set `lifecycle { create_before_destroy = true }` in the group. Apply this setting before the removal. Without it, OpenTofu removes the group first and VyOS rejects the commit. If this occurs, change `members` first, then remove the group in a second apply. The same is applicable if you remove a BFD profile, a policy list, a firewall group, a firewall ruleset or a VRF together with the reference to it.
- To change the name of a VRF, first remove `vrf` from the interfaces and apply. Then change the name. `create_before_destroy` operates only if the new VRF has a different `table`.
- `create_before_destroy` cannot change the name of a VRRP group, because VyOS rejects two groups with the same VRID on one interface. Remove the old group first.
- Write a reference or `depends_on` if VyOS needs a different resource first:

  | Resource | Needs |
  |---|---|
  | `vyos_dhcp_server_network` | An interface with an address in the subnet |
  | `vyos_dns_forwarding` | An interface with the listen address |
  | `vyos_bgp_neighbor` | `vyos_bgp` |
  | `vyos_ipsec_site_to_site_peer` | `vyos_ipsec_psk`, the IKE group and the ESP group, and the VTI if you use `vti_bind` |
  | `vyos_interface_bonding`, `vyos_interface_bridge` | The members, without addresses |
  | `vyos_interface_tunnel` | An interface with the source address |
  | `vyos_vrrp_sync_group` | The VRRP groups |
  | `vyos_bfd_peer` | The BFD profile |
  | `vyos_vrf_static_route`, `vyos_vrf_static_route6` | `vyos_vrf` |
  | An interface with `vrf` | `vyos_vrf` |
  | `vyos_firewall_ipv4_*`, `vyos_firewall_ipv6_*` | The groups, and the ruleset in `jump_target` |
  | `vyos_firewall_zones` | The interfaces and the rulesets |
  | `vyos_vrf_bgp_neighbor` | `vyos_vrf_bgp` |
  | `vyos_qos_interface` | The QoS policies |
  | `vyos_policy_route`, `vyos_policy_route6` | The interfaces, the firewall groups, and the VRF in `set_vrf` |
  | `vyos_interface_openvpn`, `vyos_openconnect`, `vyos_sstp` | The PKI resources |
  | `vyos_ipsec_remote_access_connection` | `vyos_ipsec_remote_access` if you use RADIUS or DHCP, the IKE group, the ESP group, the pool and the PKI resources |
  | `vyos_l2tp` with `ipsec_settings_*` | `vyos_ipsec`, and the IKE group, the ESP group or the PKI resources that it uses |
  | `vyos_haproxy` with SSL, `vyos_rpki` with SSH | The PKI resources |
  | `vyos_wan_load_balancing` | The interfaces and the firewall groups |
  | `vyos_conntrack_sync` | The VRRP sync group, and the interfaces with an address |
  | `vyos_dhcp_server_high_availability` | `vyos_dhcp_server_network`, the interface with the source address, and the PKI resources |
  | `vyos_failover_route`, `vyos_static_arp` | The interfaces |
  | `vyos_ospf`, `vyos_ospfv3` | The interfaces, access lists and route maps |

**Warning:** `vyos_firewall_ipv4_input` with `default_action = "drop"` can stop the access to the router, also for this provider. In the same resource, write a rule that accepts TCP port 443 from your management network. Examine the plan before you apply it. The destroy operation removes all rules of the chain. VyOS then accepts the traffic, if no local zone or state policy drops it.

**Warning:** These settings can also stop the access to the router:

- `local_zone = true` in `vyos_firewall_zones`. VyOS drops all traffic to and from the router that has no applicable ruleset in `from`. An accept rule in `vyos_firewall_ipv4_input` does not prevent this. In the same resource, permit the management traffic in the two directions.
- `default_action = "drop"` in `vyos_firewall_ipv4_output`. It drops the replies of the router.
- `default_action = "drop"` in `vyos_firewall_ipv6_input` or `vyos_firewall_ipv6_output`, if you use IPv6 for the management. Also accept ICMPv6, because neighbor discovery uses it.
- A `state_policy_*_action` of `drop` or `reject` in `vyos_firewall_global_options`. VyOS applies it before the rules of each chain.
- `default_action = "drop"` in a `vyos_firewall_*_raw` resource. These chains operate before `input` and `output`, thus an accept rule there does not help.
- `default_action = "drop"` in a `vyos_firewall_bridge_*` resource, if the management traffic uses a bridge. It also drops ARP.
- A rule with `notrack` for the management traffic. The replies then do not match the rules for `established` connections.
- `vyos_policy_route` or `vyos_policy_route6` on the management interface, if a rule drops the traffic or uses a different table.
- A service on TCP port 443. OpenConnect and SSTP use this port by default, and HAProxy frequently uses it. A `vyos_virtual_server` with port 443 on the management address also takes the API traffic. The HTTPS API of VyOS has the same port. Set a different port or `listen_address`.

**Warning:** VyOS starts `vyos_l2tp` without IPsec, and gives no error, if `vpn ipsec` does not exist. The user traffic then has no encryption. Always use `vyos_ipsec` together with `ipsec_settings_*`.

**Warning:** OpenTofu ignores an unknown attribute name in a map entry or an object. In a firewall rule, a condition with an incorrect name has no effect, and the rule can match too much traffic. The provider gives a warning only if a firewall rule with the action `accept` or `notrack`, a rule in `vyos_policy_route`, or an ignore rule in `vyos_system_conntrack`, has no condition. See [development.md](docs/development.md#attributes-in-maps-and-objects). Examine the plan.

**Warning:** The destroy operation of `vyos_ssh` stops SSH access to the router. The destroy operation of `vyos_system_login_user` removes the account. Before you do this, make sure that you have a different access. To prevent a mistake, set `lifecycle { prevent_destroy = true }`.

**Warning:** The state contains secrets. Use [state encryption](https://opentofu.org/docs/language/state/encryption/).

**Warning:** The attributes agree with VyOS Stream 2026.03 (branch 1.5). An older 1.5 version does not know some of them, and rejects the commit. For example, Stream 1.5-2025-Q2 does not know `mac` of a dummy interface and `multi_hop_source_address` of a static route.

All router tests pass on VyOS Stream 2026.03. The tests used virtual machines, and did not examine the traffic. The LTS version was not tested. Test your configuration on your VyOS version before you use it in production.

## Why the provider does not use go-vyos

The VyOS documentation refers to [go-vyos](https://docs.vyos.io/en/rolling/automation/vyos-govyos.html), a Go library for the same API. It is a [project of one author](https://github.com/ganawaj/go-vyos), not of VyOS. We examined version v0.1.0 (November 2024, the only version). The provider has its own small client in `internal/client`, for these reasons:

| Subject | go-vyos v0.1.0 | This provider needs |
|---|---|---|
| Commit | The methods `Conf.Set` and `Conf.Delete` make different requests, thus different commits | One commit with all `delete` and `set` commands. VyOS rejects many changes that come in two parts. |
| Path | The `Conf` methods use one text and divide it at each space | A list of items. A value can contain spaces, for example a description. |
| Rejected commit | The method gives no Go error. The caller must examine `Success`. | An error with the VyOS message, without the API key and other secrets |
| TLS | `Insecure()`. `WithURL` and `WithToken` replace the HTTP client that the caller supplies, and its TLS settings. A CA certificate is possible only if you do not use these methods. | A CA certificate file and a server name |
| Lost connection | No special function | The provider must know if VyOS possibly received the change. It then reads the router again. |

It is possible to use only `NewRequest` and `Do` of the library. But then the provider must do all of the work above itself, and the library gives almost no advantage.

The library has functions that this provider does not need: `show`, `generate`, `reset`, restart and images. It has no types for the VyOS configuration, thus it does not replace the schema of this provider.
