# Resources

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

Each page contains examples, the notes, the attributes and the import ID.

## Interfaces

Physical ports, bonds, bridges, tunnels and virtual interfaces.

| Resource | Function |
|---|---|
| [`vyos_interface_ethernet`](vyos_interface_ethernet.md) | Configures an Ethernet port and its VLANs. |
| [`vyos_interface_bonding`](vyos_interface_bonding.md) | Joins two or more Ethernet ports to one logical port, for example with LACP. |
| [`vyos_interface_bridge`](vyos_interface_bridge.md) | Connects two or more interfaces to one Ethernet network (layer 2). |
| [`vyos_interface_dummy`](vyos_interface_dummy.md) | Makes an interface that is always up and does not depend on a port. |
| [`vyos_interface_loopback`](vyos_interface_loopback.md) | Adds addresses to the loopback interface `lo`. |
| [`vyos_interface_pseudo_ethernet`](vyos_interface_pseudo_ethernet.md) | Makes an interface with its own MAC address on top of a different interface (MACVLAN). |
| [`vyos_virtual_ethernets`](vyos_virtual_ethernets.md) | Makes pairs of virtual Ethernet interfaces. |
| [`vyos_interface_tunnel`](vyos_interface_tunnel.md) | Makes a tunnel without encryption, for example GRE, IPIP, SIT or ERSPAN. |
| [`vyos_interface_vti`](vyos_interface_vti.md) | Makes a virtual tunnel interface (VTI) for a route-based IPsec VPN. |
| [`vyos_interface_vxlan`](vyos_interface_vxlan.md) | Makes a VXLAN interface. |
| [`vyos_interface_wireguard`](vyos_interface_wireguard.md) | Makes a WireGuard interface with its peers. |
| [`vyos_interface_openvpn`](vyos_interface_openvpn.md) | Makes an OpenVPN interface as a server, a client or a site-to-site tunnel. |
| [`vyos_interface_pppoe`](vyos_interface_pppoe.md) | Connects to an internet provider with PPPoE, for example on a DSL or fiber line. |

## Static routing

Static routes, routing tables and ARP entries.

| Resource | Function |
|---|---|
| [`vyos_static_route`](vyos_static_route.md) | Configures one static IPv4 route. |
| [`vyos_static_route6`](vyos_static_route6.md) | Configures one static IPv6 route. |
| [`vyos_static_table`](vyos_static_table.md) | Configures an extra routing table with its routes. |
| [`vyos_static_arp`](vyos_static_arp.md) | Configures static ARP entries on one interface. |
| [`vyos_failover_route`](vyos_failover_route.md) | Configures a route with gateways that VyOS examines at regular intervals. |

## Dynamic routing

BGP, OSPF, IS-IS, MPLS, segment routing, BFD and RPKI.

| Resource | Function |
|---|---|
| [`vyos_bgp`](vyos_bgp.md) | Configures the BGP process: the AS number, the networks, the peer groups and the general parameters. |
| [`vyos_bgp_neighbor`](vyos_bgp_neighbor.md) | Configures one BGP neighbor with its filters and its address families. |
| [`vyos_ospf`](vyos_ospf.md) | Configures OSPF for IPv4 with its areas and interfaces. |
| [`vyos_ospfv3`](vyos_ospfv3.md) | Configures OSPFv3 for IPv6 with its areas and interfaces. |
| [`vyos_isis`](vyos_isis.md) | Configures the IS-IS routing protocol with its interfaces. |
| [`vyos_mpls`](vyos_mpls.md) | Configures MPLS and the label distribution protocol (LDP). |
| [`vyos_segment_routing`](vyos_segment_routing.md) | Configures segment routing with IPv6 (SRv6) and its locators. |
| [`vyos_bfd_profile`](vyos_bfd_profile.md) | Configures a BFD profile with the intervals for the detection of a fault. |
| [`vyos_bfd_peer`](vyos_bfd_peer.md) | Configures one BFD peer. |
| [`vyos_rpki`](vyos_rpki.md) | Connects the router to RPKI validators. |

## Routing policy

Filters for routes, and routing that depends on the source or the type of the traffic.

| Resource | Function |
|---|---|
| [`vyos_prefix_list`](vyos_prefix_list.md) | Configures a list of IPv4 prefixes to filter routes. |
| [`vyos_prefix_list6`](vyos_prefix_list6.md) | Configures a list of IPv6 prefixes to filter routes. |
| [`vyos_route_map`](vyos_route_map.md) | Configures a route map. |
| [`vyos_as_path_list`](vyos_as_path_list.md) | Configures a list of regular expressions for the BGP AS path. |
| [`vyos_community_list`](vyos_community_list.md) | Configures a list of BGP communities. |
| [`vyos_extcommunity_list`](vyos_extcommunity_list.md) | Configures a list of extended BGP communities, for example route targets. |
| [`vyos_large_community_list`](vyos_large_community_list.md) | Configures a list of large BGP communities (three numbers of 32 bits). |
| [`vyos_access_list`](vyos_access_list.md) | Configures a numbered IPv4 access list to filter routes. |
| [`vyos_access_list6`](vyos_access_list6.md) | Configures an IPv6 access list to filter routes. |
| [`vyos_policy_route`](vyos_policy_route.md) | Configures policy-based routing for IPv4 traffic through the router. |
| [`vyos_policy_route6`](vyos_policy_route6.md) | Configures policy-based routing for IPv6 traffic through the router. |
| [`vyos_policy_local_route`](vyos_policy_local_route.md) | Configures policy-based routing for IPv4 traffic from the router itself. |
| [`vyos_policy_local_route6`](vyos_policy_local_route6.md) | Configures policy-based routing for IPv6 traffic from the router itself. |

## VRF

Independent routing tables on one router, and the protocols in them.

| Resource | Function |
|---|---|
| [`vyos_vrf`](vyos_vrf.md) | Makes a VRF, which is an independent routing instance. |
| [`vyos_vrf_static_route`](vyos_vrf_static_route.md) | Configures one static IPv4 route in a VRF. |
| [`vyos_vrf_static_route6`](vyos_vrf_static_route6.md) | Configures one static IPv6 route in a VRF. |
| [`vyos_vrf_bgp`](vyos_vrf_bgp.md) | Configures the BGP process in a VRF. |
| [`vyos_vrf_bgp_neighbor`](vyos_vrf_bgp_neighbor.md) | Configures one BGP neighbor in a VRF. |
| [`vyos_vrf_ospf`](vyos_vrf_ospf.md) | Configures OSPF for IPv4 in a VRF. |
| [`vyos_vrf_ospfv3`](vyos_vrf_ospfv3.md) | Configures OSPFv3 for IPv6 in a VRF. |
| [`vyos_vrf_isis`](vyos_vrf_isis.md) | Configures IS-IS in a VRF. |

## Firewall

Chains, rulesets, zones and global options of the firewall.

| Resource | Function |
|---|---|
| [`vyos_firewall_ipv4_input`](vyos_firewall_ipv4_input.md) | Filters the IPv4 traffic to the router itself, for example SSH, DNS and the HTTPS API. |
| [`vyos_firewall_ipv4_forward`](vyos_firewall_ipv4_forward.md) | Filters the IPv4 traffic through the router, for example between the LAN and the internet. |
| [`vyos_firewall_ipv4_output`](vyos_firewall_ipv4_output.md) | Filters the IPv4 traffic that the router itself sends. |
| [`vyos_firewall_ipv4_ruleset`](vyos_firewall_ipv4_ruleset.md) | Configures an IPv4 ruleset with a name. |
| [`vyos_firewall_ipv4_prerouting_raw`](vyos_firewall_ipv4_prerouting_raw.md) | Filters all IPv4 traffic that arrives, before connection tracking. |
| [`vyos_firewall_ipv4_output_raw`](vyos_firewall_ipv4_output_raw.md) | Filters the IPv4 traffic that the router itself sends, before connection tracking. |
| [`vyos_firewall_ipv6_input`](vyos_firewall_ipv6_input.md) | Filters the IPv6 traffic to the router itself. |
| [`vyos_firewall_ipv6_forward`](vyos_firewall_ipv6_forward.md) | Filters the IPv6 traffic through the router. |
| [`vyos_firewall_ipv6_output`](vyos_firewall_ipv6_output.md) | Filters the IPv6 traffic that the router itself sends. |
| [`vyos_firewall_ipv6_ruleset`](vyos_firewall_ipv6_ruleset.md) | Configures an IPv6 ruleset with a name. |
| [`vyos_firewall_ipv6_prerouting_raw`](vyos_firewall_ipv6_prerouting_raw.md) | Filters all IPv6 traffic that arrives, before connection tracking. |
| [`vyos_firewall_ipv6_output_raw`](vyos_firewall_ipv6_output_raw.md) | Filters the IPv6 traffic that the router itself sends, before connection tracking. |
| [`vyos_firewall_bridge_forward`](vyos_firewall_bridge_forward.md) | Filters the Ethernet traffic between the ports of a bridge. |
| [`vyos_firewall_bridge_input`](vyos_firewall_bridge_input.md) | Filters the Ethernet traffic from a bridge to the router itself. |
| [`vyos_firewall_bridge_output`](vyos_firewall_bridge_output.md) | Filters the Ethernet traffic from the router itself to a bridge. |
| [`vyos_firewall_bridge_prerouting`](vyos_firewall_bridge_prerouting.md) | Filters the Ethernet traffic that arrives on a bridge, before connection tracking. |
| [`vyos_firewall_bridge_ruleset`](vyos_firewall_bridge_ruleset.md) | Configures a bridge ruleset with a name. |
| [`vyos_firewall_zones`](vyos_firewall_zones.md) | Configures a zone firewall. |
| [`vyos_firewall_global_options`](vyos_firewall_global_options.md) | Configures the options for the full firewall, for example the state policy, ICMP redirects and the timeouts of connections. |
| [`vyos_firewall_flowtable`](vyos_firewall_flowtable.md) | Configures a flowtable. |

## Firewall groups

Lists of addresses, networks, ports and interfaces for the firewall, NAT and policy routes.

| Resource | Function |
|---|---|
| [`vyos_firewall_address_group`](vyos_firewall_address_group.md) | Configures a list of IPv4 addresses and address ranges. |
| [`vyos_firewall_network_group`](vyos_firewall_network_group.md) | Configures a list of IPv4 networks. |
| [`vyos_firewall_ipv6_address_group`](vyos_firewall_ipv6_address_group.md) | Configures a list of IPv6 addresses and address ranges. |
| [`vyos_firewall_ipv6_network_group`](vyos_firewall_ipv6_network_group.md) | Configures a list of IPv6 networks. |
| [`vyos_firewall_port_group`](vyos_firewall_port_group.md) | Configures a list of ports, port ranges and service names. |
| [`vyos_firewall_interface_group`](vyos_firewall_interface_group.md) | Configures a list of interfaces for firewall rules. |
| [`vyos_firewall_mac_group`](vyos_firewall_mac_group.md) | Configures a list of MAC addresses. |
| [`vyos_firewall_domain_group`](vyos_firewall_domain_group.md) | Configures a list of domain names. |
| [`vyos_firewall_remote_group`](vyos_firewall_remote_group.md) | Configures a group that VyOS downloads from a URL, for example a list of known attackers. |
| [`vyos_firewall_dynamic_address_group`](vyos_firewall_dynamic_address_group.md) | Configures an IPv4 group that the firewall fills itself. |
| [`vyos_firewall_ipv6_dynamic_address_group`](vyos_firewall_ipv6_dynamic_address_group.md) | Configures an IPv6 group that the firewall fills itself. |

## NAT

Address translation.

| Resource | Function |
|---|---|
| [`vyos_nat_source_rule`](vyos_nat_source_rule.md) | Changes the source address of the traffic. |
| [`vyos_nat_destination_rule`](vyos_nat_destination_rule.md) | Changes the destination address of the traffic. |
| [`vyos_nat_static_rule`](vyos_nat_static_rule.md) | Connects one public address to one internal address in the two directions (1:1 NAT). |

## Services

DHCP, DNS, NTP, SSH, SNMP and the monitoring exporters.

| Resource | Function |
|---|---|
| [`vyos_dhcp_server_network`](vyos_dhcp_server_network.md) | Configures the DHCP server for one network, with address ranges, options and fixed addresses. |
| [`vyos_dhcp_server_high_availability`](vyos_dhcp_server_high_availability.md) | Connects the DHCP servers of two routers. |
| [`vyos_dhcp_relay`](vyos_dhcp_relay.md) | Sends the DHCP requests of a network to a DHCP server in a different network. |
| [`vyos_dhcpv6_relay`](vyos_dhcpv6_relay.md) | Sends the DHCPv6 requests of a network to a DHCPv6 server in a different network. |
| [`vyos_dns_forwarding`](vyos_dns_forwarding.md) | Configures a DNS resolver with a cache for the clients. |
| [`vyos_ntp`](vyos_ntp.md) | Configures the time servers of the router, and can also give the time to clients. |
| [`vyos_ssh`](vyos_ssh.md) | Configures the SSH server of the router. |
| [`vyos_snmp`](vyos_snmp.md) | Configures the SNMP agent for the monitoring of the router. |
| [`vyos_monitoring_node_exporter`](vyos_monitoring_node_exporter.md) | Starts the Prometheus exporter for the operating system, for example CPU, memory and interfaces. |
| [`vyos_monitoring_frr_exporter`](vyos_monitoring_frr_exporter.md) | Starts the Prometheus exporter for the routing protocols, for example the BGP sessions. |
| [`vyos_monitoring_blackbox_exporter`](vyos_monitoring_blackbox_exporter.md) | Starts the Prometheus exporter that examines other systems with ICMP and DNS from the router. |
| [`vyos_monitoring_telegraf`](vyos_monitoring_telegraf.md) | Sends the metrics of the router to InfluxDB, or gives them to Prometheus. |

## System

The host name, users, logs, kernel parameters and connection tracking.

| Resource | Function |
|---|---|
| [`vyos_system`](vyos_system.md) | Configures the host name, the domain, the DNS servers of the router itself, the time zone and static host names. |
| [`vyos_system_login`](vyos_system_login.md) | Configures RADIUS, TACACS+, the banners and the timeout for the users of the router. |
| [`vyos_system_login_user`](vyos_system_login_user.md) | Configures one local user account with its password and its SSH keys. |
| [`vyos_system_option`](vyos_system_option.md) | Configures different options of the system, for example the performance profile, the keyboard and the kernel options. |
| [`vyos_system_sysctl`](vyos_system_sysctl.md) | Sets kernel parameters. |
| [`vyos_system_conntrack`](vyos_system_conntrack.md) | Configures connection tracking, for example the size of the table, the timeouts and the modules for FTP or SIP. |
| [`vyos_system_syslog`](vyos_system_syslog.md) | Configures the local log and sends the log messages to remote servers. |

## High availability

Two routers that replace each other, and the synchronization between them.

| Resource | Function |
|---|---|
| [`vyos_vrrp_group`](vyos_vrrp_group.md) | Configures one VRRP group. |
| [`vyos_vrrp_sync_group`](vyos_vrrp_sync_group.md) | Joins VRRP groups. |
| [`vyos_vrrp_global`](vyos_vrrp_global.md) | Configures the general parameters of VRRP, for example the version, the start delay and gratuitous ARP. |
| [`vyos_virtual_server`](vyos_virtual_server.md) | Distributes TCP or UDP connections to many servers (layer 4). |
| [`vyos_conntrack_sync`](vyos_conntrack_sync.md) | Copies the connection table to a second router. |
| [`vyos_config_sync`](vyos_config_sync.md) | Makes VyOS send selected parts of its configuration to a second router after each commit. |

## Load balancing

The distribution of connections to servers or to internet providers.

| Resource | Function |
|---|---|
| [`vyos_haproxy`](vyos_haproxy.md) | Configures a reverse proxy for HTTP and TCP with HAProxy. |
| [`vyos_wan_load_balancing`](vyos_wan_load_balancing.md) | Distributes the connections of the LAN to two or more internet providers. |

## VPN

IPsec between sites, and access for remote users. WireGuard and OpenVPN are in the category Interfaces.

| Resource | Function |
|---|---|
| [`vyos_ipsec`](vyos_ipsec.md) | Configures the general options of IPsec. |
| [`vyos_ipsec_ike_group`](vyos_ipsec_ike_group.md) | Configures the encryption of the first phase of IPsec (IKE), which makes the connection between the two sides. |
| [`vyos_ipsec_esp_group`](vyos_ipsec_esp_group.md) | Configures the encryption of the second phase of IPsec (ESP), which protects the data. |
| [`vyos_ipsec_psk`](vyos_ipsec_psk.md) | Configures a pre-shared key for IPsec. |
| [`vyos_ipsec_site_to_site_peer`](vyos_ipsec_site_to_site_peer.md) | Configures an IPsec VPN to a different site. |
| [`vyos_ipsec_remote_access`](vyos_ipsec_remote_access.md) | Configures the RADIUS servers and the DHCP options for all IPsec connections of remote users. |
| [`vyos_ipsec_remote_access_pool`](vyos_ipsec_remote_access_pool.md) | Configures the addresses and the DNS servers that remote IPsec users get. |
| [`vyos_ipsec_remote_access_connection`](vyos_ipsec_remote_access_connection.md) | Configures an IKEv2 VPN for remote users. |
| [`vyos_openconnect`](vyos_openconnect.md) | Configures an SSL VPN for remote users with the OpenConnect or Cisco AnyConnect client. |
| [`vyos_sstp`](vyos_sstp.md) | Configures an SSTP VPN for remote users. |
| [`vyos_l2tp`](vyos_l2tp.md) | Configures an L2TP VPN for remote users. |

## PKI

Certificates and keys for the VPN, HAProxy and other services.

| Resource | Function |
|---|---|
| [`vyos_pki_ca`](vyos_pki_ca.md) | Puts the certificate of a certificate authority (CA) on the router. |
| [`vyos_pki_certificate`](vyos_pki_certificate.md) | Puts a certificate and its private key on the router, or gets them from an ACME server such as Let's Encrypt. |
| [`vyos_pki_key_pair`](vyos_pki_key_pair.md) | Puts a public key, a private key, or the two on the router. |
| [`vyos_pki_dh`](vyos_pki_dh.md) | Puts Diffie-Hellman parameters on the router. |
| [`vyos_pki_openssh`](vyos_pki_openssh.md) | Puts an OpenSSH key on the router. |
| [`vyos_pki_openvpn_shared_secret`](vyos_pki_openvpn_shared_secret.md) | Puts an OpenVPN shared secret on the router. |

## QoS

Priorities and limits for the traffic.

| Resource | Function |
|---|---|
| [`vyos_qos_interface`](vyos_qos_interface.md) | Connects QoS policies to an interface, for the traffic that goes out (`egress`) and that comes in (`ingress`). |
| [`vyos_qos_policy_shaper`](vyos_qos_policy_shaper.md) | Divides the bandwidth between classes of traffic (HTB). |
| [`vyos_qos_policy_shaper_hfsc`](vyos_qos_policy_shaper_hfsc.md) | Divides the bandwidth between classes of traffic with service curves (HFSC). |
| [`vyos_qos_policy_limiter`](vyos_qos_policy_limiter.md) | Limits the traffic that comes in. |
| [`vyos_qos_policy_cake`](vyos_qos_policy_cake.md) | Limits the bandwidth and shares it equally between the hosts and the connections. |
| [`vyos_qos_policy_fq_codel`](vyos_qos_policy_fq_codel.md) | Shares an interface between the connections and keeps the delay small. |
| [`vyos_qos_policy_fair_queue`](vyos_qos_policy_fair_queue.md) | Shares an interface equally between the connections (SFQ). |
| [`vyos_qos_policy_drop_tail`](vyos_qos_policy_drop_tail.md) | Configures a simple queue with a maximum length. |
| [`vyos_qos_policy_rate_control`](vyos_qos_policy_rate_control.md) | Limits the bandwidth of an interface with a token bucket (TBF). |
| [`vyos_qos_policy_priority_queue`](vyos_qos_policy_priority_queue.md) | Sends the classes with a smaller number first. |
| [`vyos_qos_policy_round_robin`](vyos_qos_policy_round_robin.md) | Gives each class a turn to send (DRR). |
| [`vyos_qos_policy_random_detect`](vyos_qos_policy_random_detect.md) | Drops some packets before the queue is full (WRED). |
| [`vyos_qos_policy_network_emulator`](vyos_qos_policy_network_emulator.md) | Simulates a bad network with delay, loss and errors. |
| [`vyos_qos_traffic_match_group`](vyos_qos_traffic_match_group.md) | Configures a list of conditions that many QoS policies can use. |

## Other configuration

All VyOS paths that have no resource of their own.

| Resource | Function |
|---|---|
| [`vyos_config`](vyos_config.md) | Manages any VyOS path as JSON. |
