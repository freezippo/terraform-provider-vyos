---
page_title: "vyos_config_sync Resource"
subcategory: "High availability"
description: |-
  Makes VyOS send selected parts of its configuration to a second router after each commit.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_config_sync

Makes VyOS send selected parts of its configuration to a second router after each commit.

VyOS path: `service config-sync`

> **Warning:** VyOS does not examine the certificate of the second router. The request contains the API key and the sections, also the private keys in `section_pki` and `section_vpn`. Use a dedicated link or a VPN between the routers, and a different API key for this function.

## Example Usage

```hcl
# The second router gets the firewall, NAT and DHCP configuration of this router.
resource "vyos_config_sync" "router2" {
  mode              = "load"
  secondary_address = "10.0.254.2"
  secondary_key     = var.router2_api_key

  section_firewall = true
  section_nat      = true
  section_service  = { dhcp_server = true, dns = true }
}
```

Declare `var.router2_api_key` as an input variable with `sensitive = true`. Do not write secrets in the configuration.

## Notes

- A router has only one resource of this type.
- VyOS sends the sections only after a commit that changes one of them. The creation of the resource does not send the existing configuration.
- `mode = "load"` replaces the sections on the second router. `mode = "set"` only adds: a firewall rule that you remove on the first router stays on the second router.
- An empty section, for example `section_interfaces = {}`, synchronizes all of that section. The provider rejects this for `section_service` and `section_system`, because they contain the API keys and the users. Do not synchronize `interfaces` if the two routers have different addresses.
- VyOS does not save the configuration on the second router. After a reboot, that router has its old configuration.
- OpenTofu shows no error if the synchronization fails, and the log of the first router does not show a rejected commit. Examine the configuration of the second router.
- Do not manage the same sections of the second router with OpenTofu.
- If the second router does not reply, each commit that changes a section can wait for `secondary_timeout` (60 seconds by default). Keep the value below 100, because the provider waits 120 seconds for a reply.

## Schema

### Required

- `mode` (String) Synchronization mode. Values: `load` or `set`.
- `secondary_address` (String) IP address. Values: an IPv4 address, an IPv6 address or a domain name.
- `secondary_key` (String, Sensitive) HTTP API key.

### Optional

- `secondary_port` (Number) Port number used by connection. Value: 1 to 65535. VyOS default: `443`.
- `secondary_timeout` (Number) Connection API timeout. Value: 1 to 3600. VyOS default: `60`.
- `section_firewall` (Boolean) Firewall.
- `section_interfaces` (Object) Interfaces. See the [nested schema](#nested--section_interfaces).
- `section_nat` (Boolean) NAT.
- `section_nat66` (Boolean) NAT66.
- `section_pki` (Boolean) Public key infrastructure (PKI).
- `section_policy` (Boolean) Routing policy.
- `section_protocols` (Object) Routing protocols. See the [nested schema](#nested--section_protocols).
- `section_qos` (Object) Quality of Service (QoS). See the [nested schema](#nested--section_qos).
- `section_service` (Object) System services. See the [nested schema](#nested--section_service).
- `section_system` (Object) System parameters. See the [nested schema](#nested--section_system).
- `section_vpn` (Boolean) Virtual Private Network (VPN).
- `section_vrf` (Boolean) Virtual Routing and Forwarding.

<a id="nested--section_interfaces"></a>
### Nested schema for `section_interfaces`

Optional:

- `bonding` (Boolean) Bonding interface.
- `bridge` (Boolean) Bridge interface.
- `dummy` (Boolean) Dummy interface.
- `ethernet` (Boolean) Ethernet interface.
- `geneve` (Boolean) GENEVE interface.
- `input` (Boolean) Input interface.
- `l2tpv3` (Boolean) L2TPv3 interface.
- `loopback` (Boolean) Loopback interface.
- `macsec` (Boolean) MACsec interface.
- `openvpn` (Boolean) OpenVPN interface.
- `pppoe` (Boolean) PPPoE interface.
- `pseudo_ethernet` (Boolean) Pseudo-Ethernet interface.
- `sstpc` (Boolean) SSTP client interface.
- `tunnel` (Boolean) Tunnel interface.
- `virtual_ethernet` (Boolean) Virtual Ethernet interface.
- `vti` (Boolean) Virtual tunnel interface.
- `vxlan` (Boolean) VXLAN interface.
- `wireguard` (Boolean) Wireguard interface.
- `wireless` (Boolean) Wireless interface.
- `wwan` (Boolean) WWAN interface.

<a id="nested--section_protocols"></a>
### Nested schema for `section_protocols`

Optional:

- `babel` (Boolean) Babel Routing Protocol.
- `bfd` (Boolean) Bidirectional Forwarding Detection (BFD).
- `bgp` (Boolean) Border Gateway Protocol (BGP).
- `failover` (Boolean) Failover route.
- `igmp_proxy` (Boolean) Internet Group Management Protocol (IGMP) proxy.
- `isis` (Boolean) Intermediate System to Intermediate System (IS-IS).
- `mpls` (Boolean) Multiprotocol Label Switching (MPLS).
- `nhrp` (Boolean) Next Hop Resolution Protocol (NHRP) parameters.
- `ospf` (Boolean) Open Shortest Path First (OSPF).
- `ospfv3` (Boolean) Open Shortest Path First (OSPF) for IPv6.
- `pim` (Boolean) Protocol Independent Multicast (PIM) and IGMP.
- `pim6` (Boolean) Protocol Independent Multicast for IPv6 (PIMv6) and MLD.
- `rip` (Boolean) Routing Information Protocol (RIP) parameters.
- `ripng` (Boolean) Routing Information Protocol (RIPng) parameters.
- `rpki` (Boolean) Resource Public Key Infrastructure (RPKI).
- `segment_routing` (Boolean) Segment Routing.
- `static` (Boolean) Static Routing.

<a id="nested--section_qos"></a>
### Nested schema for `section_qos`

Optional:

- `interface` (Boolean) Interface to apply QoS policy.
- `policy` (Boolean) Service Policy definitions.

<a id="nested--section_service"></a>
### Nested schema for `section_service`

Optional:

- `console_server` (Boolean) Serial Console Server.
- `dhcp_relay` (Boolean) Host Configuration Protocol (DHCP) relay agent.
- `dhcp_server` (Boolean) Dynamic Host Configuration Protocol (DHCP) for DHCP server.
- `dhcpv6_relay` (Boolean) DHCPv6 Relay Agent parameters.
- `dhcpv6_server` (Boolean) DHCP for IPv6 (DHCPv6) server.
- `dns` (Boolean) Domain Name System (DNS) related services.
- `lldp` (Boolean) LLDP settings.
- `mdns` (Boolean) Multicast DNS (mDNS) parameters.
- `monitoring` (Boolean) Monitoring services.
- `ndp_proxy` (Boolean) Neighbor Discovery Protocol (NDP) Proxy.
- `ntp` (Boolean) Network Time Protocol (NTP) configuration.
- `snmp` (Boolean) Simple Network Management Protocol (SNMP).
- `tftp_server` (Boolean) Trivial File Transfer Protocol (TFTP) server.
- `webproxy` (Boolean) Webproxy service settings.

<a id="nested--section_system"></a>
### Nested schema for `section_system`

Optional:

- `conntrack` (Boolean) Connection Tracking.
- `flow_accounting` (Boolean) Flow accounting.
- `login` (Boolean) System User Login.
- `option` (Boolean) System Options.
- `sflow` (Boolean) sFlow.
- `static_host_mapping` (Boolean) Map host names to addresses.
- `sysctl` (Boolean) Configure kernel parameters at runtime.
- `time_zone` (Boolean) Local time zone.

## Import

The ID is always `service config-sync`.

```bash
tofu import vyos_config_sync.router2 'service config-sync'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_config_sync.router2
  id = "service config-sync"
}
```

## Related documents

- [`vyos_vrrp_group`](vyos_vrrp_group.md)
- [`vyos_conntrack_sync`](vyos_conntrack_sync.md)
