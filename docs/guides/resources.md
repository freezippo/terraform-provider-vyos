---
page_title: "Resources by category"
description: |-
  All resources and data sources of the provider, by category.
---

# Resources by category

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

Each page contains examples, the notes, the attributes and the import ID. The [data sources](#data-sources) are at the end.

## Interfaces

Physical ports, bonds, bridges, tunnels and virtual interfaces.

| Resource | Function |
|---|---|
| [`vyos_interface_ethernet`](../resources/interface_ethernet.md) | Configures an Ethernet port and its VLANs. |
| [`vyos_interface_bonding`](../resources/interface_bonding.md) | Joins two or more Ethernet ports to one logical port, for example with LACP. |
| [`vyos_interface_bridge`](../resources/interface_bridge.md) | Connects two or more interfaces to one Ethernet network (layer 2). |
| [`vyos_interface_dummy`](../resources/interface_dummy.md) | Makes an interface that is always up and does not depend on a port. |
| [`vyos_interface_loopback`](../resources/interface_loopback.md) | Adds addresses to the loopback interface `lo`. |
| [`vyos_interface_pseudo_ethernet`](../resources/interface_pseudo_ethernet.md) | Makes an interface with its own MAC address on top of a different interface (MACVLAN). |
| [`vyos_virtual_ethernets`](../resources/virtual_ethernets.md) | Makes pairs of virtual Ethernet interfaces. |
| [`vyos_interface_tunnel`](../resources/interface_tunnel.md) | Makes a tunnel without encryption, for example GRE, IPIP, SIT or ERSPAN. |
| [`vyos_interface_vti`](../resources/interface_vti.md) | Makes a virtual tunnel interface (VTI) for a route-based IPsec VPN. |
| [`vyos_interface_vxlan`](../resources/interface_vxlan.md) | Makes a VXLAN interface. |
| [`vyos_interface_wireguard`](../resources/interface_wireguard.md) | Makes a WireGuard interface with its peers. |
| [`vyos_interface_openvpn`](../resources/interface_openvpn.md) | Makes an OpenVPN interface as a server, a client or a site-to-site tunnel. |
| [`vyos_interface_pppoe`](../resources/interface_pppoe.md) | Connects to an internet provider with PPPoE, for example on a DSL or fiber line. |

## Static routing

Static routes, routing tables and ARP entries.

| Resource | Function |
|---|---|
| [`vyos_static_route`](../resources/static_route.md) | Configures one static IPv4 route. |
| [`vyos_static_route6`](../resources/static_route6.md) | Configures one static IPv6 route. |
| [`vyos_static_table`](../resources/static_table.md) | Configures an extra routing table with its routes. |
| [`vyos_static_arp`](../resources/static_arp.md) | Configures static ARP entries on one interface. |
| [`vyos_failover_route`](../resources/failover_route.md) | Configures a route with gateways that VyOS examines at regular intervals. |

## Dynamic routing

BGP, OSPF, IS-IS, MPLS, segment routing, BFD and RPKI.

| Resource | Function |
|---|---|
| [`vyos_bgp`](../resources/bgp.md) | Configures the BGP process: the AS number, the networks, the peer groups and the general parameters. |
| [`vyos_bgp_neighbor`](../resources/bgp_neighbor.md) | Configures one BGP neighbor with its filters and its address families. |
| [`vyos_ospf`](../resources/ospf.md) | Configures OSPF for IPv4 with its areas and interfaces. |
| [`vyos_ospfv3`](../resources/ospfv3.md) | Configures OSPFv3 for IPv6 with its areas and interfaces. |
| [`vyos_isis`](../resources/isis.md) | Configures the IS-IS routing protocol with its interfaces. |
| [`vyos_mpls`](../resources/mpls.md) | Configures MPLS and the label distribution protocol (LDP). |
| [`vyos_segment_routing`](../resources/segment_routing.md) | Configures segment routing with IPv6 (SRv6) and its locators. |
| [`vyos_bfd_profile`](../resources/bfd_profile.md) | Configures a BFD profile with the intervals for the detection of a fault. |
| [`vyos_bfd_peer`](../resources/bfd_peer.md) | Configures one BFD peer. |
| [`vyos_rpki`](../resources/rpki.md) | Connects the router to RPKI validators. |

## Routing policy

Filters for routes, and routing that depends on the source or the type of the traffic.

| Resource | Function |
|---|---|
| [`vyos_prefix_list`](../resources/prefix_list.md) | Configures a list of IPv4 prefixes to filter routes. |
| [`vyos_prefix_list6`](../resources/prefix_list6.md) | Configures a list of IPv6 prefixes to filter routes. |
| [`vyos_route_map`](../resources/route_map.md) | Configures a route map. |
| [`vyos_as_path_list`](../resources/as_path_list.md) | Configures a list of regular expressions for the BGP AS path. |
| [`vyos_community_list`](../resources/community_list.md) | Configures a list of BGP communities. |
| [`vyos_extcommunity_list`](../resources/extcommunity_list.md) | Configures a list of extended BGP communities, for example route targets. |
| [`vyos_large_community_list`](../resources/large_community_list.md) | Configures a list of large BGP communities (three numbers of 32 bits). |
| [`vyos_access_list`](../resources/access_list.md) | Configures a numbered IPv4 access list to filter routes. |
| [`vyos_access_list6`](../resources/access_list6.md) | Configures an IPv6 access list to filter routes. |
| [`vyos_policy_route`](../resources/policy_route.md) | Configures policy-based routing for IPv4 traffic through the router. |
| [`vyos_policy_route6`](../resources/policy_route6.md) | Configures policy-based routing for IPv6 traffic through the router. |
| [`vyos_policy_local_route`](../resources/policy_local_route.md) | Configures policy-based routing for IPv4 traffic from the router itself. |
| [`vyos_policy_local_route6`](../resources/policy_local_route6.md) | Configures policy-based routing for IPv6 traffic from the router itself. |

## VRF

Independent routing tables on one router, and the protocols in them.

| Resource | Function |
|---|---|
| [`vyos_vrf`](../resources/vrf.md) | Makes a VRF, which is an independent routing instance. |
| [`vyos_vrf_static_route`](../resources/vrf_static_route.md) | Configures one static IPv4 route in a VRF. |
| [`vyos_vrf_static_route6`](../resources/vrf_static_route6.md) | Configures one static IPv6 route in a VRF. |
| [`vyos_vrf_bgp`](../resources/vrf_bgp.md) | Configures the BGP process in a VRF. |
| [`vyos_vrf_bgp_neighbor`](../resources/vrf_bgp_neighbor.md) | Configures one BGP neighbor in a VRF. |
| [`vyos_vrf_ospf`](../resources/vrf_ospf.md) | Configures OSPF for IPv4 in a VRF. |
| [`vyos_vrf_ospfv3`](../resources/vrf_ospfv3.md) | Configures OSPFv3 for IPv6 in a VRF. |
| [`vyos_vrf_isis`](../resources/vrf_isis.md) | Configures IS-IS in a VRF. |

## Firewall

Chains, rulesets, zones and global options of the firewall.

| Resource | Function |
|---|---|
| [`vyos_firewall_ipv4_input`](../resources/firewall_ipv4_input.md) | Filters the IPv4 traffic to the router itself, for example SSH, DNS and the HTTPS API. |
| [`vyos_firewall_ipv4_forward`](../resources/firewall_ipv4_forward.md) | Filters the IPv4 traffic through the router, for example between the LAN and the internet. |
| [`vyos_firewall_ipv4_output`](../resources/firewall_ipv4_output.md) | Filters the IPv4 traffic that the router itself sends. |
| [`vyos_firewall_ipv4_ruleset`](../resources/firewall_ipv4_ruleset.md) | Configures an IPv4 ruleset with a name. |
| [`vyos_firewall_ipv4_prerouting_raw`](../resources/firewall_ipv4_prerouting_raw.md) | Filters all IPv4 traffic that arrives, before connection tracking. |
| [`vyos_firewall_ipv4_output_raw`](../resources/firewall_ipv4_output_raw.md) | Filters the IPv4 traffic that the router itself sends, before connection tracking. |
| [`vyos_firewall_ipv6_input`](../resources/firewall_ipv6_input.md) | Filters the IPv6 traffic to the router itself. |
| [`vyos_firewall_ipv6_forward`](../resources/firewall_ipv6_forward.md) | Filters the IPv6 traffic through the router. |
| [`vyos_firewall_ipv6_output`](../resources/firewall_ipv6_output.md) | Filters the IPv6 traffic that the router itself sends. |
| [`vyos_firewall_ipv6_ruleset`](../resources/firewall_ipv6_ruleset.md) | Configures an IPv6 ruleset with a name. |
| [`vyos_firewall_ipv6_prerouting_raw`](../resources/firewall_ipv6_prerouting_raw.md) | Filters all IPv6 traffic that arrives, before connection tracking. |
| [`vyos_firewall_ipv6_output_raw`](../resources/firewall_ipv6_output_raw.md) | Filters the IPv6 traffic that the router itself sends, before connection tracking. |
| [`vyos_firewall_bridge_forward`](../resources/firewall_bridge_forward.md) | Filters the Ethernet traffic between the ports of a bridge. |
| [`vyos_firewall_bridge_input`](../resources/firewall_bridge_input.md) | Filters the Ethernet traffic from a bridge to the router itself. |
| [`vyos_firewall_bridge_output`](../resources/firewall_bridge_output.md) | Filters the Ethernet traffic from the router itself to a bridge. |
| [`vyos_firewall_bridge_prerouting`](../resources/firewall_bridge_prerouting.md) | Filters the Ethernet traffic that arrives on a bridge, before connection tracking. |
| [`vyos_firewall_bridge_ruleset`](../resources/firewall_bridge_ruleset.md) | Configures a bridge ruleset with a name. |
| [`vyos_firewall_zones`](../resources/firewall_zones.md) | Configures a zone firewall. |
| [`vyos_firewall_global_options`](../resources/firewall_global_options.md) | Configures the options for the full firewall, for example the state policy, ICMP redirects and the timeouts of connections. |
| [`vyos_firewall_flowtable`](../resources/firewall_flowtable.md) | Configures a flowtable. |

## Firewall groups

Lists of addresses, networks, ports and interfaces for the firewall, NAT and policy routes.

| Resource | Function |
|---|---|
| [`vyos_firewall_address_group`](../resources/firewall_address_group.md) | Configures a list of IPv4 addresses and address ranges. |
| [`vyos_firewall_network_group`](../resources/firewall_network_group.md) | Configures a list of IPv4 networks. |
| [`vyos_firewall_ipv6_address_group`](../resources/firewall_ipv6_address_group.md) | Configures a list of IPv6 addresses and address ranges. |
| [`vyos_firewall_ipv6_network_group`](../resources/firewall_ipv6_network_group.md) | Configures a list of IPv6 networks. |
| [`vyos_firewall_port_group`](../resources/firewall_port_group.md) | Configures a list of ports, port ranges and service names. |
| [`vyos_firewall_interface_group`](../resources/firewall_interface_group.md) | Configures a list of interfaces for firewall rules. |
| [`vyos_firewall_mac_group`](../resources/firewall_mac_group.md) | Configures a list of MAC addresses. |
| [`vyos_firewall_domain_group`](../resources/firewall_domain_group.md) | Configures a list of domain names. |
| [`vyos_firewall_remote_group`](../resources/firewall_remote_group.md) | Configures a group that VyOS downloads from a URL, for example a list of known attackers. |
| [`vyos_firewall_dynamic_address_group`](../resources/firewall_dynamic_address_group.md) | Configures an IPv4 group that the firewall fills itself. |
| [`vyos_firewall_ipv6_dynamic_address_group`](../resources/firewall_ipv6_dynamic_address_group.md) | Configures an IPv6 group that the firewall fills itself. |

## NAT

Address translation.

| Resource | Function |
|---|---|
| [`vyos_nat_source_rule`](../resources/nat_source_rule.md) | Changes the source address of the traffic. |
| [`vyos_nat_destination_rule`](../resources/nat_destination_rule.md) | Changes the destination address of the traffic. |
| [`vyos_nat_static_rule`](../resources/nat_static_rule.md) | Connects one public address to one internal address in the two directions (1:1 NAT). |

## Services

DHCP, DNS, NTP, SSH, SNMP and the monitoring exporters.

| Resource | Function |
|---|---|
| [`vyos_dhcp_server_network`](../resources/dhcp_server_network.md) | Configures the DHCP server for one network, with address ranges, options and fixed addresses. |
| [`vyos_dhcp_server_high_availability`](../resources/dhcp_server_high_availability.md) | Connects the DHCP servers of two routers. |
| [`vyos_dhcp_relay`](../resources/dhcp_relay.md) | Sends the DHCP requests of a network to a DHCP server in a different network. |
| [`vyos_dhcpv6_relay`](../resources/dhcpv6_relay.md) | Sends the DHCPv6 requests of a network to a DHCPv6 server in a different network. |
| [`vyos_dns_forwarding`](../resources/dns_forwarding.md) | Configures a DNS resolver with a cache for the clients. |
| [`vyos_ntp`](../resources/ntp.md) | Configures the time servers of the router, and can also give the time to clients. |
| [`vyos_ssh`](../resources/ssh.md) | Configures the SSH server of the router. |
| [`vyos_snmp`](../resources/snmp.md) | Configures the SNMP agent for the monitoring of the router. |
| [`vyos_monitoring_node_exporter`](../resources/monitoring_node_exporter.md) | Starts the Prometheus exporter for the operating system, for example CPU, memory and interfaces. |
| [`vyos_monitoring_frr_exporter`](../resources/monitoring_frr_exporter.md) | Starts the Prometheus exporter for the routing protocols, for example the BGP sessions. |
| [`vyos_monitoring_blackbox_exporter`](../resources/monitoring_blackbox_exporter.md) | Starts the Prometheus exporter that examines other systems with ICMP and DNS from the router. |
| [`vyos_monitoring_telegraf`](../resources/monitoring_telegraf.md) | Sends the metrics of the router to InfluxDB, or gives them to Prometheus. |

## System

The host name, users, logs, kernel parameters and connection tracking.

| Resource | Function |
|---|---|
| [`vyos_system`](../resources/system.md) | Configures the host name, the domain, the DNS servers of the router itself, the time zone and static host names. |
| [`vyos_system_login`](../resources/system_login.md) | Configures RADIUS, TACACS+, the banners and the timeout for the users of the router. |
| [`vyos_system_login_user`](../resources/system_login_user.md) | Configures one local user account with its password and its SSH keys. |
| [`vyos_system_option`](../resources/system_option.md) | Configures different options of the system, for example the performance profile, the keyboard and the kernel options. |
| [`vyos_system_sysctl`](../resources/system_sysctl.md) | Sets kernel parameters. |
| [`vyos_system_conntrack`](../resources/system_conntrack.md) | Configures connection tracking, for example the size of the table, the timeouts and the modules for FTP or SIP. |
| [`vyos_system_syslog`](../resources/system_syslog.md) | Configures the local log and sends the log messages to remote servers. |

## High availability

Two routers that replace each other, and the synchronization between them.

| Resource | Function |
|---|---|
| [`vyos_vrrp_group`](../resources/vrrp_group.md) | Configures one VRRP group. |
| [`vyos_vrrp_sync_group`](../resources/vrrp_sync_group.md) | Joins VRRP groups. |
| [`vyos_vrrp_global`](../resources/vrrp_global.md) | Configures the general parameters of VRRP, for example the version, the start delay and gratuitous ARP. |
| [`vyos_virtual_server`](../resources/virtual_server.md) | Distributes TCP or UDP connections to many servers (layer 4). |
| [`vyos_conntrack_sync`](../resources/conntrack_sync.md) | Copies the connection table to a second router. |
| [`vyos_config_sync`](../resources/config_sync.md) | Makes VyOS send selected parts of its configuration to a second router after each commit. |

## Load balancing

The distribution of connections to servers or to internet providers.

| Resource | Function |
|---|---|
| [`vyos_haproxy`](../resources/haproxy.md) | Configures a reverse proxy for HTTP and TCP with HAProxy. |
| [`vyos_wan_load_balancing`](../resources/wan_load_balancing.md) | Distributes the connections of the LAN to two or more internet providers. |

## VPN

IPsec between sites, and access for remote users. WireGuard and OpenVPN are in the category Interfaces.

| Resource | Function |
|---|---|
| [`vyos_ipsec`](../resources/ipsec.md) | Configures the general options of IPsec. |
| [`vyos_ipsec_ike_group`](../resources/ipsec_ike_group.md) | Configures the encryption of the first phase of IPsec (IKE), which makes the connection between the two sides. |
| [`vyos_ipsec_esp_group`](../resources/ipsec_esp_group.md) | Configures the encryption of the second phase of IPsec (ESP), which protects the data. |
| [`vyos_ipsec_psk`](../resources/ipsec_psk.md) | Configures a pre-shared key for IPsec. |
| [`vyos_ipsec_site_to_site_peer`](../resources/ipsec_site_to_site_peer.md) | Configures an IPsec VPN to a different site. |
| [`vyos_ipsec_remote_access`](../resources/ipsec_remote_access.md) | Configures the RADIUS servers and the DHCP options for all IPsec connections of remote users. |
| [`vyos_ipsec_remote_access_pool`](../resources/ipsec_remote_access_pool.md) | Configures the addresses and the DNS servers that remote IPsec users get. |
| [`vyos_ipsec_remote_access_connection`](../resources/ipsec_remote_access_connection.md) | Configures an IKEv2 VPN for remote users. |
| [`vyos_openconnect`](../resources/openconnect.md) | Configures an SSL VPN for remote users with the OpenConnect or Cisco AnyConnect client. |
| [`vyos_sstp`](../resources/sstp.md) | Configures an SSTP VPN for remote users. |
| [`vyos_l2tp`](../resources/l2tp.md) | Configures an L2TP VPN for remote users. |

## PKI

Certificates and keys for the VPN, HAProxy and other services.

| Resource | Function |
|---|---|
| [`vyos_pki_ca`](../resources/pki_ca.md) | Puts the certificate of a certificate authority (CA) on the router. |
| [`vyos_pki_certificate`](../resources/pki_certificate.md) | Puts a certificate and its private key on the router, or gets them from an ACME server such as Let's Encrypt. |
| [`vyos_pki_key_pair`](../resources/pki_key_pair.md) | Puts a public key, a private key, or the two on the router. |
| [`vyos_pki_dh`](../resources/pki_dh.md) | Puts Diffie-Hellman parameters on the router. |
| [`vyos_pki_openssh`](../resources/pki_openssh.md) | Puts an OpenSSH key on the router. |
| [`vyos_pki_openvpn_shared_secret`](../resources/pki_openvpn_shared_secret.md) | Puts an OpenVPN shared secret on the router. |

## QoS

Priorities and limits for the traffic.

| Resource | Function |
|---|---|
| [`vyos_qos_interface`](../resources/qos_interface.md) | Connects QoS policies to an interface, for the traffic that goes out (`egress`) and that comes in (`ingress`). |
| [`vyos_qos_policy_shaper`](../resources/qos_policy_shaper.md) | Divides the bandwidth between classes of traffic (HTB). |
| [`vyos_qos_policy_shaper_hfsc`](../resources/qos_policy_shaper_hfsc.md) | Divides the bandwidth between classes of traffic with service curves (HFSC). |
| [`vyos_qos_policy_limiter`](../resources/qos_policy_limiter.md) | Limits the traffic that comes in. |
| [`vyos_qos_policy_cake`](../resources/qos_policy_cake.md) | Limits the bandwidth and shares it equally between the hosts and the connections. |
| [`vyos_qos_policy_fq_codel`](../resources/qos_policy_fq_codel.md) | Shares an interface between the connections and keeps the delay small. |
| [`vyos_qos_policy_fair_queue`](../resources/qos_policy_fair_queue.md) | Shares an interface equally between the connections (SFQ). |
| [`vyos_qos_policy_drop_tail`](../resources/qos_policy_drop_tail.md) | Configures a simple queue with a maximum length. |
| [`vyos_qos_policy_rate_control`](../resources/qos_policy_rate_control.md) | Limits the bandwidth of an interface with a token bucket (TBF). |
| [`vyos_qos_policy_priority_queue`](../resources/qos_policy_priority_queue.md) | Sends the classes with a smaller number first. |
| [`vyos_qos_policy_round_robin`](../resources/qos_policy_round_robin.md) | Gives each class a turn to send (DRR). |
| [`vyos_qos_policy_random_detect`](../resources/qos_policy_random_detect.md) | Drops some packets before the queue is full (WRED). |
| [`vyos_qos_policy_network_emulator`](../resources/qos_policy_network_emulator.md) | Simulates a bad network with delay, loss and errors. |
| [`vyos_qos_traffic_match_group`](../resources/qos_traffic_match_group.md) | Configures a list of conditions that many QoS policies can use. |

## Other configuration

All VyOS paths that have no resource of their own.

| Resource | Function |
|---|---|
| [`vyos_config`](../resources/config.md) | Manages any VyOS path as JSON. |

## Data sources

A data source reads the router and changes nothing. For examples, see [Solve problems with data sources](data-source-recipes.md).

| Data source | Function |
|---|---|
| [`vyos_config`](../data-sources/config.md) | Reads the configuration below any VyOS path. |
| [`vyos_system_info`](../data-sources/system_info.md) | Reads the version, the host name and the hardware of the router. |
| [`vyos_interfaces`](../data-sources/interfaces.md) | Reads the current state of all interfaces, also the addresses from DHCP and PPPoE. |
| [`vyos_bgp_neighbors`](../data-sources/bgp_neighbors.md) | Reads the state of the BGP sessions. |
| [`vyos_ipsec_status`](../data-sources/ipsec_status.md) | Reads the state of the IPsec connections. |
| [`vyos_routes`](../data-sources/routes.md) | Reads the routing table of the router. |
| [`vyos_show`](../data-sources/show.md) | Gives the output of any `show` command. |
