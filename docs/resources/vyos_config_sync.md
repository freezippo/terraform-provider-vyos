# vyos_config_sync

<!-- cmd/gen makes this file. Do not change it. -->

Configuration synchronization.

VyOS path: `service config-sync`

## Import

```bash
tofu import vyos_config_sync.example 'service config-sync'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `mode` | string, required | Synchronization mode. Rule: the pattern ^(?:(load\|set))$. |
| `secondary_address` | string, required | IP address. Rule: the VyOS format ipv4-address or the VyOS format ipv6-address or the VyOS format fqdn. |
| `secondary_key` | string, required, sensitive | HTTP API key. |
| `secondary_port` | number | Port number used by connection. Rule: Port number must be in range 1 to 65535. VyOS default: `443`. |
| `secondary_timeout` | number | Connection API timeout. Rule: the range 1 to 3600. VyOS default: `60`. |
| `section_firewall` | bool | Firewall. |
| `section_interfaces` | object | Interfaces. See the section below. |
| `section_nat` | bool | NAT. |
| `section_nat66` | bool | NAT66. |
| `section_pki` | bool | Public key infrastructure (PKI). |
| `section_policy` | bool | Routing policy. |
| `section_protocols` | object | Routing protocols. See the section below. |
| `section_qos` | object | Quality of Service (QoS). See the section below. |
| `section_service` | object | System services. See the section below. |
| `section_system` | object | System parameters. See the section below. |
| `section_vpn` | bool | Virtual Private Network (VPN). |
| `section_vrf` | bool | Virtual Routing and Forwarding. |

### `section_interfaces`

| Attribute | Type | Description |
|---|---|---|
| `bonding` | bool | Bonding interface. |
| `bridge` | bool | Bridge interface. |
| `dummy` | bool | Dummy interface. |
| `ethernet` | bool | Ethernet interface. |
| `geneve` | bool | GENEVE interface. |
| `input` | bool | Input interface. |
| `l2tpv3` | bool | L2TPv3 interface. |
| `loopback` | bool | Loopback interface. |
| `macsec` | bool | MACsec interface. |
| `openvpn` | bool | OpenVPN interface. |
| `pppoe` | bool | PPPoE interface. |
| `pseudo_ethernet` | bool | Pseudo-Ethernet interface. |
| `sstpc` | bool | SSTP client interface. |
| `tunnel` | bool | Tunnel interface. |
| `virtual_ethernet` | bool | Virtual Ethernet interface. |
| `vti` | bool | Virtual tunnel interface. |
| `vxlan` | bool | VXLAN interface. |
| `wireguard` | bool | Wireguard interface. |
| `wireless` | bool | Wireless interface. |
| `wwan` | bool | WWAN interface. |

### `section_protocols`

| Attribute | Type | Description |
|---|---|---|
| `babel` | bool | Babel Routing Protocol. |
| `bfd` | bool | Bidirectional Forwarding Detection (BFD). |
| `bgp` | bool | Border Gateway Protocol (BGP). |
| `failover` | bool | Failover route. |
| `igmp_proxy` | bool | Internet Group Management Protocol (IGMP) proxy. |
| `isis` | bool | Intermediate System to Intermediate System (IS-IS). |
| `mpls` | bool | Multiprotocol Label Switching (MPLS). |
| `nhrp` | bool | Next Hop Resolution Protocol (NHRP) parameters. |
| `ospf` | bool | Open Shortest Path First (OSPF). |
| `ospfv3` | bool | Open Shortest Path First (OSPF) for IPv6. |
| `pim` | bool | Protocol Independent Multicast (PIM) and IGMP. |
| `pim6` | bool | Protocol Independent Multicast for IPv6 (PIMv6) and MLD. |
| `rip` | bool | Routing Information Protocol (RIP) parameters. |
| `ripng` | bool | Routing Information Protocol (RIPng) parameters. |
| `rpki` | bool | Resource Public Key Infrastructure (RPKI). |
| `segment_routing` | bool | Segment Routing. |
| `static` | bool | Static Routing. |

### `section_qos`

| Attribute | Type | Description |
|---|---|---|
| `interface` | bool | Interface to apply QoS policy. |
| `policy` | bool | Service Policy definitions. |

### `section_service`

| Attribute | Type | Description |
|---|---|---|
| `console_server` | bool | Serial Console Server. |
| `dhcp_relay` | bool | Host Configuration Protocol (DHCP) relay agent. |
| `dhcp_server` | bool | Dynamic Host Configuration Protocol (DHCP) for DHCP server. |
| `dhcpv6_relay` | bool | DHCPv6 Relay Agent parameters. |
| `dhcpv6_server` | bool | DHCP for IPv6 (DHCPv6) server. |
| `dns` | bool | Domain Name System (DNS) related services. |
| `lldp` | bool | LLDP settings. |
| `mdns` | bool | Multicast DNS (mDNS) parameters. |
| `monitoring` | bool | Monitoring services. |
| `ndp_proxy` | bool | Neighbor Discovery Protocol (NDP) Proxy. |
| `ntp` | bool | Network Time Protocol (NTP) configuration. |
| `snmp` | bool | Simple Network Management Protocol (SNMP). |
| `tftp_server` | bool | Trivial File Transfer Protocol (TFTP) server. |
| `webproxy` | bool | Webproxy service settings. |

### `section_system`

| Attribute | Type | Description |
|---|---|---|
| `conntrack` | bool | Connection Tracking. |
| `flow_accounting` | bool | Flow accounting. |
| `login` | bool | System User Login. |
| `option` | bool | System Options. |
| `sflow` | bool | sFlow. |
| `static_host_mapping` | bool | Map host names to addresses. |
| `sysctl` | bool | Configure kernel parameters at runtime. |
| `time_zone` | bool | Local time zone. |
