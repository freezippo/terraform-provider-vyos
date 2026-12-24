---
page_title: "vyos_dhcp_server_network Resource"
subcategory: "Services"
description: |-
  Configures the DHCP server for one network, with address ranges, options and fixed addresses.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_dhcp_server_network

Configures the DHCP server for one network, with address ranges, options and fixed addresses.

VyOS path: `service dhcp-server shared-network-name {name}`

## Example Usage

```hcl
resource "vyos_dhcp_server_network" "lan" {
  name          = "LAN"
  authoritative = true

  subnet = {
    "10.0.0.0/24" = {
      subnet_id             = 1
      lease                 = 86400
      option_default_router = "10.0.0.1"
      option_name_servers   = ["10.0.0.1"]
      option_domain_name    = "example.com"

      range = {
        main = { start = "10.0.0.100", stop = "10.0.0.199" }
      }
      static_mapping = {
        printer = { mac = "02:00:00:00:00:20", ip_address = "10.0.0.20" }
      }
    }
  }
}
```

## Dependencies

VyOS needs these items first. Refer to them, or write `depends_on`:

- An interface with an address in the subnet

## Notes

- The destroy operation also removes `service dhcp-server`, if it has no other content.
- `subnet_id` must be different for each subnet on the router. Do not change it, because VyOS connects the leases to it.
- An address in `static_mapping` can be outside of the ranges.

## Schema

### Required

- `name` (String) Name of DHCP shared network. A change replaces the resource. Value: a name with letters, digits, `-`, `_`, `.` and `+`.
- `subnet` (Map of Object) DHCP subnet for shared network. Map key: an IPv4 network, for example `192.0.2.0/24`. See the [nested schema](#nested--subnet).

### Optional

- `authoritative` (Boolean) Option to make DHCP server authoritative for this physical network.
- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `disable` (Boolean) Disable instance.
- `option_bootfile_name` (String) Bootstrap file name. Value: a text with a maximum of 253 ASCII characters.
- `option_bootfile_server` (String) Server from which the initial boot file is to be loaded. Values: an IPv4 address or a domain name.
- `option_bootfile_size` (Number) Bootstrap file size. Value: 1 to 16.
- `option_captive_portal` (String) Captive portal API endpoint.
- `option_capwap_controller` (String) Address of the CAPWAP access controller.
- `option_client_prefix_length` (Number) Specifies the clients subnet mask as per RFC 950. If unset, subnet declaration is used. Value: 0 to 32.
- `option_default_router` (String) IP address of default router. Value: an IPv4 address.
- `option_domain_name` (String) Client Domain Name. Value: a domain name.
- `option_domain_search` (List of String) Client Domain Name search list. Value: a domain name.
- `option_interface_mtu` (String) MTU for the client.
- `option_ip_forwarding` (Boolean) Enable IP forwarding on client.
- `option_ipv6_only_preferred` (Number) Disable IPv4 on IPv6 only hosts (RFC 8925). Value: 0 to 4294967295.
- `option_name_servers` (List of String) Domain Name Servers (DNS) addresses. Value: an IPv4 address.
- `option_ntp_servers` (List of String) IP address of NTP server. Value: an IPv4 address.
- `option_pop_servers` (List of String) IP address of POP3 server. Value: an IPv4 address.
- `option_server_identifier` (String) Address for DHCP server identifier. Value: an IPv4 address.
- `option_smtp_servers` (List of String) IP address of SMTP server. Value: an IPv4 address.
- `option_static_route` (Map of Object) Classless static route destination subnet. Map key: an IPv4 network, for example `192.0.2.0/24`. See the [nested schema](#nested--option_static_route).
- `option_tftp_server_name` (String) TFTP server name. Values: an IPv4 address or a domain name.
- `option_time_offset` (String) Client subnet offset in seconds from Coordinated Universal Time (UTC). Value: a number.
- `option_time_servers` (List of String) IP address of time server. Value: an IPv4 address.
- `option_time_zone` (String) Time zone to send to clients. Uses RFC4833 options 100 and 101.
- `option_unifi_controller` (String) Address of UniFi controller. Value: an IPv4 address.
- `option_wins_servers` (List of String) IP address for Windows Internet Name Service (WINS) server. Value: an IPv4 address.
- `option_wpad_url` (String) Web Proxy Autodiscovery (WPAD) URL.
- `ping_check` (Boolean) Send an ICMP echo request to an address before the server gives it to a client.

<a id="nested--subnet"></a>
### Nested schema for `subnet.<key>`

Required:

- `subnet_id` (Number) Unique ID mapped to leases in the lease file. Value: 1 to 4294967295.

Optional:

- `client_class` (String) Name of the DHCP client class.
- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `disable` (Boolean) Disable instance.
- `exclude` (Set of String) IP address to exclude from DHCP lease range. Value: an IPv4 address.
- `ignore_client_id` (Boolean) Ignore client identifier for lease lookups.
- `lease` (Number) Lease timeout in seconds. Value: 0 to 4294967295. VyOS default: `86400`.
- `option_bootfile_name` (String) Bootstrap file name. Value: a text with a maximum of 253 ASCII characters.
- `option_bootfile_server` (String) Server from which the initial boot file is to be loaded. Values: an IPv4 address or a domain name.
- `option_bootfile_size` (Number) Bootstrap file size. Value: 1 to 16.
- `option_captive_portal` (String) Captive portal API endpoint.
- `option_capwap_controller` (String) Address of the CAPWAP access controller.
- `option_client_prefix_length` (Number) Specifies the clients subnet mask as per RFC 950. If unset, subnet declaration is used. Value: 0 to 32.
- `option_default_router` (String) IP address of default router. Value: an IPv4 address.
- `option_domain_name` (String) Client Domain Name. Value: a domain name.
- `option_domain_search` (List of String) Client Domain Name search list. Value: a domain name.
- `option_interface_mtu` (String) MTU for the client.
- `option_ip_forwarding` (Boolean) Enable IP forwarding on client.
- `option_ipv6_only_preferred` (Number) Disable IPv4 on IPv6 only hosts (RFC 8925). Value: 0 to 4294967295.
- `option_name_servers` (List of String) Domain Name Servers (DNS) addresses. Value: an IPv4 address.
- `option_ntp_servers` (List of String) IP address of NTP server. Value: an IPv4 address.
- `option_pop_servers` (List of String) IP address of POP3 server. Value: an IPv4 address.
- `option_server_identifier` (String) Address for DHCP server identifier. Value: an IPv4 address.
- `option_smtp_servers` (List of String) IP address of SMTP server. Value: an IPv4 address.
- `option_static_route` (Map of Object) Classless static route destination subnet. Map key: an IPv4 network, for example `192.0.2.0/24`. See the [nested schema](#nested--subnet--option_static_route).
- `option_tftp_server_name` (String) TFTP server name. Values: an IPv4 address or a domain name.
- `option_time_offset` (String) Client subnet offset in seconds from Coordinated Universal Time (UTC). Value: a number.
- `option_time_servers` (List of String) IP address of time server. Value: an IPv4 address.
- `option_time_zone` (String) Time zone to send to clients. Uses RFC4833 options 100 and 101.
- `option_unifi_controller` (String) Address of UniFi controller. Value: an IPv4 address.
- `option_wins_servers` (List of String) IP address for Windows Internet Name Service (WINS) server. Value: an IPv4 address.
- `option_wpad_url` (String) Web Proxy Autodiscovery (WPAD) URL.
- `ping_check` (Boolean) Send an ICMP echo request to an address before the server gives it to a client.
- `range` (Map of Object) DHCP lease range. Map key: a name with letters, digits, `-`, `_`, `.` and `+`. See the [nested schema](#nested--subnet--range).
- `static_mapping` (Map of Object) Hostname for static mapping reservation. Map key: a domain name. See the [nested schema](#nested--subnet--static_mapping).

<a id="nested--subnet--option_static_route"></a>
### Nested schema for `subnet.<key>.option_static_route.<key>`

Required:

- `next_hop` (String) IP address of router to be used to reach the destination subnet. Value: an IP address.

<a id="nested--subnet--range"></a>
### Nested schema for `subnet.<key>.range.<key>`

Required:

- `start` (String) First IP address for DHCP lease range. Value: an IPv4 address.
- `stop` (String) Last IP address for DHCP lease range. Value: an IPv4 address.

Optional:

- `client_class` (String) Name of the DHCP client class.
- `option_bootfile_name` (String) Bootstrap file name. Value: a text with a maximum of 253 ASCII characters.
- `option_bootfile_server` (String) Server from which the initial boot file is to be loaded. Values: an IPv4 address or a domain name.
- `option_bootfile_size` (Number) Bootstrap file size. Value: 1 to 16.
- `option_captive_portal` (String) Captive portal API endpoint.
- `option_capwap_controller` (String) Address of the CAPWAP access controller.
- `option_client_prefix_length` (Number) Specifies the clients subnet mask as per RFC 950. If unset, subnet declaration is used. Value: 0 to 32.
- `option_default_router` (String) IP address of default router. Value: an IPv4 address.
- `option_domain_name` (String) Client Domain Name. Value: a domain name.
- `option_domain_search` (List of String) Client Domain Name search list. Value: a domain name.
- `option_interface_mtu` (String) MTU for the client.
- `option_ip_forwarding` (Boolean) Enable IP forwarding on client.
- `option_ipv6_only_preferred` (Number) Disable IPv4 on IPv6 only hosts (RFC 8925). Value: 0 to 4294967295.
- `option_name_servers` (List of String) Domain Name Servers (DNS) addresses. Value: an IPv4 address.
- `option_ntp_servers` (List of String) IP address of NTP server. Value: an IPv4 address.
- `option_pop_servers` (List of String) IP address of POP3 server. Value: an IPv4 address.
- `option_server_identifier` (String) Address for DHCP server identifier. Value: an IPv4 address.
- `option_smtp_servers` (List of String) IP address of SMTP server. Value: an IPv4 address.
- `option_static_route` (Map of Object) Classless static route destination subnet. Map key: an IPv4 network, for example `192.0.2.0/24`. See the [nested schema](#nested--subnet--range--option_static_route).
- `option_tftp_server_name` (String) TFTP server name. Values: an IPv4 address or a domain name.
- `option_time_offset` (String) Client subnet offset in seconds from Coordinated Universal Time (UTC). Value: a number.
- `option_time_servers` (List of String) IP address of time server. Value: an IPv4 address.
- `option_time_zone` (String) Time zone to send to clients. Uses RFC4833 options 100 and 101.
- `option_unifi_controller` (String) Address of UniFi controller. Value: an IPv4 address.
- `option_wins_servers` (List of String) IP address for Windows Internet Name Service (WINS) server. Value: an IPv4 address.
- `option_wpad_url` (String) Web Proxy Autodiscovery (WPAD) URL.

<a id="nested--subnet--range--option_static_route"></a>
### Nested schema for `subnet.<key>.range.<key>.option_static_route.<key>`

Required:

- `next_hop` (String) IP address of router to be used to reach the destination subnet. Value: an IP address.

<a id="nested--subnet--static_mapping"></a>
### Nested schema for `subnet.<key>.static_mapping.<key>`

Optional:

- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `disable` (Boolean) Disable instance.
- `duid` (String) DHCP unique identifier (DUID) to be sent by client. Value: a DUID in hexadecimal bytes, for example `00:01:00:01:12:34:56:78`.
- `ip_address` (String) Fixed IP address of static mapping. Value: an IPv4 address.
- `mac` (String) Media Access Control (MAC) address. Value: a MAC address.
- `option_bootfile_name` (String) Bootstrap file name. Value: a text with a maximum of 253 ASCII characters.
- `option_bootfile_server` (String) Server from which the initial boot file is to be loaded. Values: an IPv4 address or a domain name.
- `option_bootfile_size` (Number) Bootstrap file size. Value: 1 to 16.
- `option_captive_portal` (String) Captive portal API endpoint.
- `option_capwap_controller` (String) Address of the CAPWAP access controller.
- `option_client_prefix_length` (Number) Specifies the clients subnet mask as per RFC 950. If unset, subnet declaration is used. Value: 0 to 32.
- `option_default_router` (String) IP address of default router. Value: an IPv4 address.
- `option_domain_name` (String) Client Domain Name. Value: a domain name.
- `option_domain_search` (List of String) Client Domain Name search list. Value: a domain name.
- `option_interface_mtu` (String) MTU for the client.
- `option_ip_forwarding` (Boolean) Enable IP forwarding on client.
- `option_ipv6_only_preferred` (Number) Disable IPv4 on IPv6 only hosts (RFC 8925). Value: 0 to 4294967295.
- `option_name_servers` (List of String) Domain Name Servers (DNS) addresses. Value: an IPv4 address.
- `option_ntp_servers` (List of String) IP address of NTP server. Value: an IPv4 address.
- `option_pop_servers` (List of String) IP address of POP3 server. Value: an IPv4 address.
- `option_server_identifier` (String) Address for DHCP server identifier. Value: an IPv4 address.
- `option_smtp_servers` (List of String) IP address of SMTP server. Value: an IPv4 address.
- `option_static_route` (Map of Object) Classless static route destination subnet. Map key: an IPv4 network, for example `192.0.2.0/24`. See the [nested schema](#nested--subnet--static_mapping--option_static_route).
- `option_tftp_server_name` (String) TFTP server name. Values: an IPv4 address or a domain name.
- `option_time_offset` (String) Client subnet offset in seconds from Coordinated Universal Time (UTC). Value: a number.
- `option_time_servers` (List of String) IP address of time server. Value: an IPv4 address.
- `option_time_zone` (String) Time zone to send to clients. Uses RFC4833 options 100 and 101.
- `option_unifi_controller` (String) Address of UniFi controller. Value: an IPv4 address.
- `option_wins_servers` (List of String) IP address for Windows Internet Name Service (WINS) server. Value: an IPv4 address.
- `option_wpad_url` (String) Web Proxy Autodiscovery (WPAD) URL.

<a id="nested--subnet--static_mapping--option_static_route"></a>
### Nested schema for `subnet.<key>.static_mapping.<key>.option_static_route.<key>`

Required:

- `next_hop` (String) IP address of router to be used to reach the destination subnet. Value: an IP address.

<a id="nested--option_static_route"></a>
### Nested schema for `option_static_route.<key>`

Required:

- `next_hop` (String) IP address of router to be used to reach the destination subnet. Value: an IP address.

## Import

The ID is the value of `name`.

```bash
tofu import vyos_dhcp_server_network.lan 'LAN'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_dhcp_server_network.lan
  id = "LAN"
}
```

## Related documents

- [`vyos_dhcp_server_high_availability`](vyos_dhcp_server_high_availability.md)
- [`vyos_dns_forwarding`](vyos_dns_forwarding.md)
- [`vyos_dhcp_relay`](vyos_dhcp_relay.md)
- [Guide: Internet gateway](../guides/internet-gateway.md)
