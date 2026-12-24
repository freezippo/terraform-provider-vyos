# vyos_interface_pppoe

<!-- cmd/gen makes this file. Do not change it. -->

Point-to-Point Protocol over Ethernet (PPPoE) Interface.

VyOS path: `interfaces pppoe {name}`

## Import

```bash
tofu import vyos_interface_pppoe.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | Point-to-Point Protocol over Ethernet (PPPoE) Interface. A change replaces the resource. Rule: PPPoE interface must be named pppoeN. |
| `access_concentrator` | string | Access concentrator name. Rule: Access-concentrator name can only contain alpha-numeric letters, hyphen and underscores(max. 100 characters). |
| `addresses` | set of string | IP address. |
| `authentication_password` | string, sensitive | Password used for authentication. |
| `authentication_username` | string | Username used for authentication. Rule: Username is limited to ASCII characters only, with a total length of 128. |
| `connect_on_demand` | bool | Establishment connection automatically when traffic is sent. |
| `default_route_distance` | number | Distance for installed default route. Rule: the range 1 to 255. VyOS default: `1`. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `dhcpv6_options_duid` | string | DHCP unique identifier (DUID) to be sent by client. Rule: Invalid DUID, must be in the format h[[:h]...]. |
| `dhcpv6_options_no_release` | bool | Do not send a release message on client exit. |
| `dhcpv6_options_no_request_dns` | bool | Do not request DNS servers. |
| `dhcpv6_options_no_request_domain_name` | bool | Do not request domain name. |
| `dhcpv6_options_parameters_only` | bool | Acquire only config parameters, no address. |
| `dhcpv6_options_pd` | map of objects | DHCPv6 prefix delegation interface statement. Key rule: the range 0 to 9223372036854775807. See the section below. |
| `dhcpv6_options_rapid_commit` | bool | Wait for immediate reply instead of advertisements. |
| `dhcpv6_options_temporary` | bool | IPv6 temporary address. |
| `disable` | bool | Administratively disable interface. |
| `holdoff` | number | Delay before re-dial to the access concentrator when PPP session terminated by peer (in seconds). Rule: Holdoff must be in range 0 to 86400. VyOS default: `30`. |
| `host_uniq` | string | PPPoE RFC2516 host-uniq tag. Rule: Host-uniq must be specified as hex-adecimal byte-string (even number of HEX characters). |
| `idle_timeout` | number | Delay before disconnecting idle session (in seconds). Rule: Timeout must be in range 0 to 86400. |
| `ip_adjust_mss` | string | Adjust TCP MSS value. Rule: the pattern ^(?:(clamp-mss-to-pmtu))$ or the range 536 to 65535. |
| `ip_disable_forwarding` | bool | Disable IP forwarding on this interface. |
| `ip_source_validation` | string | Source validation by reversed path (RFC3704). Rule: the pattern ^(?:(strict\|loose\|disable))$. |
| `ipv6_address_autoconf` | bool | Enable acquisition of IPv6 address using stateless autoconfig (SLAAC). |
| `ipv6_address_interface_identifier` | string | SLAAC interface identifier. |
| `ipv6_adjust_mss` | string | Adjust TCP MSS value. Rule: the pattern ^(?:(clamp-mss-to-pmtu))$ or the range 536 to 65535. |
| `ipv6_disable_forwarding` | bool | Disable IP forwarding on this interface. |
| `local_address` | string | IPv4 address of local end of the PPPoE link. Rule: the VyOS format ipv4-address. |
| `mru` | number | Maximum Receive Unit (MRU) (default: MTU value). Rule: MRU must be between 128 and 16384. |
| `mtu` | number | Maximum Transmission Unit (MTU). Rule: MTU must be between 68 and 1500. VyOS default: `1492`. |
| `no_default_route` | bool | Do not install default route to system. |
| `no_peer_dns` | bool | Do not use DNS servers provided by the peer. |
| `remote_address` | string | IPv4 address of remote end of the PPPoE link. Rule: the VyOS format ipv4-address. |
| `service_name` | string | Service name, only connect to access concentrators advertising this. Rule: Service name must be alphanumeric only. |
| `source_interface` | string, required | Interface used to establish connection. |
| `vrf` | string | VRF instance name. Rule: VRF instance name must be 15 characters or less and can not be named as regular network interfaces. A name must starts from a letter. |

### `dhcpv6_options_pd.<key>`

| Attribute | Type | Description |
|---|---|---|
| `interfaces` | map of objects | Delegate IPv6 prefix from provider to this interface. See the section below. |
| `length` | number | Request IPv6 prefix length from peer. Rule: the range 32 to 64. VyOS default: `64`. |

### `dhcpv6_options_pd.<key>.interfaces.<key>`

| Attribute | Type | Description |
|---|---|---|
| `address` | number | Local interface address assigned to interface (default: EUI-64). Rule: the range 0 to 9223372036854775807. |
| `sla_id` | number | Interface site-Level aggregator (SLA). Rule: the range 0 to 65535. |
