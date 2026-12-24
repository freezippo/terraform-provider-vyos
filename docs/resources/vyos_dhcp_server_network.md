# vyos_dhcp_server_network

<!-- cmd/gen makes this file. Do not change it. -->

Name of DHCP shared network.

VyOS path: `service dhcp-server shared-network-name {name}`

The destroy operation also removes `service dhcp-server`, if it has no other content.

## Import

```bash
tofu import vyos_dhcp_server_network.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | Name of DHCP shared network. A change replaces the resource. Rule: Invalid shared network name. May only contain letters, numbers and .-_. |
| `authoritative` | bool | Option to make DHCP server authoritative for this physical network. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `disable` | bool | Disable instance. |
| `option_bootfile_name` | string | Bootstrap file name. Rule: the pattern ^(?:[[:ascii:]]{1,253})$. |
| `option_bootfile_server` | string | Server from which the initial boot file is to be loaded. Rule: the VyOS format ipv4-address or the VyOS format fqdn. |
| `option_bootfile_size` | number | Bootstrap file size. Rule: the range 1 to 16. |
| `option_captive_portal` | string | Captive portal API endpoint. |
| `option_capwap_controller` | string |  |
| `option_client_prefix_length` | number | Specifies the clients subnet mask as per RFC 950. If unset, subnet declaration is used. Rule: DHCP client prefix length must be 0 to 32. |
| `option_default_router` | string | IP address of default router. Rule: the VyOS format ipv4-address. |
| `option_domain_name` | string | Client Domain Name. Rule: Invalid domain name (RFC 1123 section 2). May only contain letters, numbers and .-_. |
| `option_domain_search` | list of string | Client Domain Name search list. Rule: Invalid domain name (RFC 1123 section 2). May only contain letters, numbers, period, and underscore. |
| `option_interface_mtu` | string |  |
| `option_ip_forwarding` | bool | Enable IP forwarding on client. |
| `option_ipv6_only_preferred` | number | Disable IPv4 on IPv6 only hosts (RFC 8925). Rule: Seconds must be between 0 and 4294967295 (49 days). |
| `option_name_servers` | list of string | Domain Name Servers (DNS) addresses. Rule: the VyOS format ipv4-address. |
| `option_ntp_servers` | list of string | IP address of NTP server. Rule: the VyOS format ipv4-address. |
| `option_pop_servers` | list of string | IP address of POP3 server. Rule: the VyOS format ipv4-address. |
| `option_server_identifier` | string | Address for DHCP server identifier. Rule: the VyOS format ipv4-address. |
| `option_smtp_servers` | list of string | IP address of SMTP server. Rule: the VyOS format ipv4-address. |
| `option_static_route` | map of objects | Classless static route destination subnet. Key rule: the VyOS format ipv4-prefix. See the section below. |
| `option_tftp_server_name` | string | TFTP server name. Rule: the VyOS format ipv4-address or the VyOS format fqdn. |
| `option_time_offset` | string | Client subnet offset in seconds from Coordinated Universal Time (UTC). Rule: Invalid time offset value. |
| `option_time_servers` | list of string | IP address of time server. Rule: the VyOS format ipv4-address. |
| `option_time_zone` | string | Time zone to send to clients. Uses RFC4833 options 100 and 101. |
| `option_unifi_controller` | string | Address of UniFi controller. Rule: the VyOS format ipv4-address. |
| `option_wins_servers` | list of string | IP address for Windows Internet Name Service (WINS) server. Rule: the VyOS format ipv4-address. |
| `option_wpad_url` | string | Web Proxy Autodiscovery (WPAD) URL. |
| `ping_check` | bool |  |
| `subnet` | map of objects, required | DHCP subnet for shared network. Key rule: Invalid IPv4 subnet definition. See the section below. |

### `option_static_route.<key>`

| Attribute | Type | Description |
|---|---|---|
| `next_hop` | string, required | IP address of router to be used to reach the destination subnet. Rule: the VyOS format ip-address. |

### `subnet.<key>`

| Attribute | Type | Description |
|---|---|---|
| `client_class` | string |  |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `disable` | bool | Disable instance. |
| `exclude` | set of string | IP address to exclude from DHCP lease range. Rule: the VyOS format ipv4-address. |
| `ignore_client_id` | bool | Ignore client identifier for lease lookups. |
| `lease` | number | Lease timeout in seconds. Rule: DHCP lease time must be between 0 and 4294967295 (49 days). VyOS default: `86400`. |
| `option_bootfile_name` | string | Bootstrap file name. Rule: the pattern ^(?:[[:ascii:]]{1,253})$. |
| `option_bootfile_server` | string | Server from which the initial boot file is to be loaded. Rule: the VyOS format ipv4-address or the VyOS format fqdn. |
| `option_bootfile_size` | number | Bootstrap file size. Rule: the range 1 to 16. |
| `option_captive_portal` | string | Captive portal API endpoint. |
| `option_capwap_controller` | string |  |
| `option_client_prefix_length` | number | Specifies the clients subnet mask as per RFC 950. If unset, subnet declaration is used. Rule: DHCP client prefix length must be 0 to 32. |
| `option_default_router` | string | IP address of default router. Rule: the VyOS format ipv4-address. |
| `option_domain_name` | string | Client Domain Name. Rule: Invalid domain name (RFC 1123 section 2). May only contain letters, numbers and .-_. |
| `option_domain_search` | list of string | Client Domain Name search list. Rule: Invalid domain name (RFC 1123 section 2). May only contain letters, numbers, period, and underscore. |
| `option_interface_mtu` | string |  |
| `option_ip_forwarding` | bool | Enable IP forwarding on client. |
| `option_ipv6_only_preferred` | number | Disable IPv4 on IPv6 only hosts (RFC 8925). Rule: Seconds must be between 0 and 4294967295 (49 days). |
| `option_name_servers` | list of string | Domain Name Servers (DNS) addresses. Rule: the VyOS format ipv4-address. |
| `option_ntp_servers` | list of string | IP address of NTP server. Rule: the VyOS format ipv4-address. |
| `option_pop_servers` | list of string | IP address of POP3 server. Rule: the VyOS format ipv4-address. |
| `option_server_identifier` | string | Address for DHCP server identifier. Rule: the VyOS format ipv4-address. |
| `option_smtp_servers` | list of string | IP address of SMTP server. Rule: the VyOS format ipv4-address. |
| `option_static_route` | map of objects | Classless static route destination subnet. Key rule: the VyOS format ipv4-prefix. See the section below. |
| `option_tftp_server_name` | string | TFTP server name. Rule: the VyOS format ipv4-address or the VyOS format fqdn. |
| `option_time_offset` | string | Client subnet offset in seconds from Coordinated Universal Time (UTC). Rule: Invalid time offset value. |
| `option_time_servers` | list of string | IP address of time server. Rule: the VyOS format ipv4-address. |
| `option_time_zone` | string | Time zone to send to clients. Uses RFC4833 options 100 and 101. |
| `option_unifi_controller` | string | Address of UniFi controller. Rule: the VyOS format ipv4-address. |
| `option_wins_servers` | list of string | IP address for Windows Internet Name Service (WINS) server. Rule: the VyOS format ipv4-address. |
| `option_wpad_url` | string | Web Proxy Autodiscovery (WPAD) URL. |
| `ping_check` | bool |  |
| `range` | map of objects | DHCP lease range. Key rule: Invalid range name, may only be alphanumeric, dot and hyphen. See the section below. |
| `static_mapping` | map of objects | Hostname for static mapping reservation. Key rule: Invalid static mapping hostname. See the section below. |
| `subnet_id` | number, required | Unique ID mapped to leases in the lease file. Rule: the range 1 to 4294967295. |

### `subnet.<key>.option_static_route.<key>`

| Attribute | Type | Description |
|---|---|---|
| `next_hop` | string, required | IP address of router to be used to reach the destination subnet. Rule: the VyOS format ip-address. |

### `subnet.<key>.range.<key>`

| Attribute | Type | Description |
|---|---|---|
| `client_class` | string |  |
| `option_bootfile_name` | string | Bootstrap file name. Rule: the pattern ^(?:[[:ascii:]]{1,253})$. |
| `option_bootfile_server` | string | Server from which the initial boot file is to be loaded. Rule: the VyOS format ipv4-address or the VyOS format fqdn. |
| `option_bootfile_size` | number | Bootstrap file size. Rule: the range 1 to 16. |
| `option_captive_portal` | string | Captive portal API endpoint. |
| `option_capwap_controller` | string |  |
| `option_client_prefix_length` | number | Specifies the clients subnet mask as per RFC 950. If unset, subnet declaration is used. Rule: DHCP client prefix length must be 0 to 32. |
| `option_default_router` | string | IP address of default router. Rule: the VyOS format ipv4-address. |
| `option_domain_name` | string | Client Domain Name. Rule: Invalid domain name (RFC 1123 section 2). May only contain letters, numbers and .-_. |
| `option_domain_search` | list of string | Client Domain Name search list. Rule: Invalid domain name (RFC 1123 section 2). May only contain letters, numbers, period, and underscore. |
| `option_interface_mtu` | string |  |
| `option_ip_forwarding` | bool | Enable IP forwarding on client. |
| `option_ipv6_only_preferred` | number | Disable IPv4 on IPv6 only hosts (RFC 8925). Rule: Seconds must be between 0 and 4294967295 (49 days). |
| `option_name_servers` | list of string | Domain Name Servers (DNS) addresses. Rule: the VyOS format ipv4-address. |
| `option_ntp_servers` | list of string | IP address of NTP server. Rule: the VyOS format ipv4-address. |
| `option_pop_servers` | list of string | IP address of POP3 server. Rule: the VyOS format ipv4-address. |
| `option_server_identifier` | string | Address for DHCP server identifier. Rule: the VyOS format ipv4-address. |
| `option_smtp_servers` | list of string | IP address of SMTP server. Rule: the VyOS format ipv4-address. |
| `option_static_route` | map of objects | Classless static route destination subnet. Key rule: the VyOS format ipv4-prefix. See the section below. |
| `option_tftp_server_name` | string | TFTP server name. Rule: the VyOS format ipv4-address or the VyOS format fqdn. |
| `option_time_offset` | string | Client subnet offset in seconds from Coordinated Universal Time (UTC). Rule: Invalid time offset value. |
| `option_time_servers` | list of string | IP address of time server. Rule: the VyOS format ipv4-address. |
| `option_time_zone` | string | Time zone to send to clients. Uses RFC4833 options 100 and 101. |
| `option_unifi_controller` | string | Address of UniFi controller. Rule: the VyOS format ipv4-address. |
| `option_wins_servers` | list of string | IP address for Windows Internet Name Service (WINS) server. Rule: the VyOS format ipv4-address. |
| `option_wpad_url` | string | Web Proxy Autodiscovery (WPAD) URL. |
| `start` | string, required | First IP address for DHCP lease range. Rule: the VyOS format ipv4-address. |
| `stop` | string, required | Last IP address for DHCP lease range. Rule: the VyOS format ipv4-address. |

### `subnet.<key>.range.<key>.option_static_route.<key>`

| Attribute | Type | Description |
|---|---|---|
| `next_hop` | string, required | IP address of router to be used to reach the destination subnet. Rule: the VyOS format ip-address. |

### `subnet.<key>.static_mapping.<key>`

| Attribute | Type | Description |
|---|---|---|
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `disable` | bool | Disable instance. |
| `duid` | string | DHCP unique identifier (DUID) to be sent by client. Rule: Invalid DUID, must be in the format h[[:h]...]. |
| `ip_address` | string | Fixed IP address of static mapping. Rule: the VyOS format ipv4-address. |
| `mac` | string | Media Access Control (MAC) address. Rule: the VyOS format mac-address. |
| `option_bootfile_name` | string | Bootstrap file name. Rule: the pattern ^(?:[[:ascii:]]{1,253})$. |
| `option_bootfile_server` | string | Server from which the initial boot file is to be loaded. Rule: the VyOS format ipv4-address or the VyOS format fqdn. |
| `option_bootfile_size` | number | Bootstrap file size. Rule: the range 1 to 16. |
| `option_captive_portal` | string | Captive portal API endpoint. |
| `option_capwap_controller` | string |  |
| `option_client_prefix_length` | number | Specifies the clients subnet mask as per RFC 950. If unset, subnet declaration is used. Rule: DHCP client prefix length must be 0 to 32. |
| `option_default_router` | string | IP address of default router. Rule: the VyOS format ipv4-address. |
| `option_domain_name` | string | Client Domain Name. Rule: Invalid domain name (RFC 1123 section 2). May only contain letters, numbers and .-_. |
| `option_domain_search` | list of string | Client Domain Name search list. Rule: Invalid domain name (RFC 1123 section 2). May only contain letters, numbers, period, and underscore. |
| `option_interface_mtu` | string |  |
| `option_ip_forwarding` | bool | Enable IP forwarding on client. |
| `option_ipv6_only_preferred` | number | Disable IPv4 on IPv6 only hosts (RFC 8925). Rule: Seconds must be between 0 and 4294967295 (49 days). |
| `option_name_servers` | list of string | Domain Name Servers (DNS) addresses. Rule: the VyOS format ipv4-address. |
| `option_ntp_servers` | list of string | IP address of NTP server. Rule: the VyOS format ipv4-address. |
| `option_pop_servers` | list of string | IP address of POP3 server. Rule: the VyOS format ipv4-address. |
| `option_server_identifier` | string | Address for DHCP server identifier. Rule: the VyOS format ipv4-address. |
| `option_smtp_servers` | list of string | IP address of SMTP server. Rule: the VyOS format ipv4-address. |
| `option_static_route` | map of objects | Classless static route destination subnet. Key rule: the VyOS format ipv4-prefix. See the section below. |
| `option_tftp_server_name` | string | TFTP server name. Rule: the VyOS format ipv4-address or the VyOS format fqdn. |
| `option_time_offset` | string | Client subnet offset in seconds from Coordinated Universal Time (UTC). Rule: Invalid time offset value. |
| `option_time_servers` | list of string | IP address of time server. Rule: the VyOS format ipv4-address. |
| `option_time_zone` | string | Time zone to send to clients. Uses RFC4833 options 100 and 101. |
| `option_unifi_controller` | string | Address of UniFi controller. Rule: the VyOS format ipv4-address. |
| `option_wins_servers` | list of string | IP address for Windows Internet Name Service (WINS) server. Rule: the VyOS format ipv4-address. |
| `option_wpad_url` | string | Web Proxy Autodiscovery (WPAD) URL. |

### `subnet.<key>.static_mapping.<key>.option_static_route.<key>`

| Attribute | Type | Description |
|---|---|---|
| `next_hop` | string, required | IP address of router to be used to reach the destination subnet. Rule: the VyOS format ip-address. |
