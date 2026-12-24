---
page_title: "vyos_sstp Resource"
subcategory: "VPN"
description: |-
  Configures an SSTP VPN for remote users.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_sstp

Configures an SSTP VPN for remote users. Windows contains the client.

VyOS path: `vpn sstp`

> **Warning:** The HTTPS API of VyOS uses TCP port 443. This service has the same default port. Set a different port or a different listen address, or you can lose the access for OpenTofu.

## Example Usage

```hcl
resource "vyos_pki_ca" "vpn" {
  name        = "vpn"
  certificate = replace(file("ca.pem"), "/-----[^-]+-----|\\s/", "")
}

resource "vyos_pki_certificate" "vpn" {
  name        = "vpn-server"
  certificate = replace(file("server.pem"), "/-----[^-]+-----|\\s/", "")
  private_key = var.private_key
}

resource "vyos_sstp" "main" {
  port               = 4443 # the HTTPS API uses 443
  ssl_ca_certificate = vyos_pki_ca.vpn.name
  ssl_certificate    = vyos_pki_certificate.vpn.name

  gateway_address = "10.0.240.1"
  client_ip_pools = { USERS = { ranges = ["10.0.240.0/24"] } }
  default_pool    = "USERS"
  name_servers    = ["10.0.0.1"]

  authentication_mode        = "local"
  authentication_protocols   = ["mschap-v2"]
  authentication_local_users = { alice = { password = var.alice_password } }
}
```

Declare `var.alice_password` and `var.private_key` as an input variable with `sensitive = true`. Do not write secrets in the configuration.

## Dependencies

VyOS needs these items first. Refer to them, or write `depends_on`:

- The PKI resources

## Notes

- A router has only one resource of this type.
- The passwords of the local users are sensitive in the plan, but the state contains them. Use state encryption.

## Schema

### Required

- `ssl_ca_certificate` (String) Certificate Authority in PKI configuration.
- `ssl_certificate` (String) Certificate in PKI configuration.

### Optional

- `authentication_local_users` (Map of Object) User name for authentication. See the [nested schema](#nested--authentication_local_users).
- `authentication_mode` (String) Authentication mode used by this server. Values: `local`, `radius` or `noauth`. VyOS default: `local`.
- `authentication_protocols` (List of String) Authentication protocol for remote access peer. Values: `pap`, `chap`, `mschap` or `mschap-v2`. VyOS default: `pap chap mschap mschap-v2`.
- `authentication_radius_accounting_interim_interval` (Number) Interval in seconds to send accounting information. Value: 1 to 3600.
- `authentication_radius_acct_interim_jitter` (Number) Maximum jitter value in seconds to be applied to accounting information interval. Value: 1 to 60.
- `authentication_radius_acct_timeout` (Number) Timeout for Interim-Update packets, terminate session afterwards. Value: 0 to 60. VyOS default: `3`.
- `authentication_radius_dynamic_author_key` (String, Sensitive) Shared secret for Dynamic Authorization Extension server.
- `authentication_radius_dynamic_author_port` (Number) Port for Dynamic Authorization Extension server (DM/CoA). Value: 1 to 65535. VyOS default: `1700`.
- `authentication_radius_dynamic_author_server` (String) IP address for Dynamic Authorization Extension server (DM/CoA). Value: an IPv4 address.
- `authentication_radius_max_try` (Number) Number of tries to send Access-Request/Accounting-Request queries. Value: 1 to 20. VyOS default: `3`.
- `authentication_radius_nas_identifier` (String) NAS-Identifier attribute sent to RADIUS.
- `authentication_radius_nas_ip_address` (String) NAS-IP-Address attribute sent to RADIUS. Value: an IPv4 address.
- `authentication_radius_preallocate_vif` (Boolean) Enable attribute NAS-Port-Id in Access-Request.
- `authentication_radius_rate_limit_attribute` (String) RADIUS attribute that contains rate information. VyOS default: `Filter-Id`.
- `authentication_radius_rate_limit_enable` (Boolean) Enable bandwidth shaping via RADIUS.
- `authentication_radius_rate_limit_multiplier` (String) Shaper multiplier. VyOS default: `1`.
- `authentication_radius_rate_limit_vendor` (String) Vendor dictionary.
- `authentication_radius_servers` (Map of Object) RADIUS server configuration. Map key: an IPv4 address. See the [nested schema](#nested--authentication_radius_servers).
- `authentication_radius_source_address` (String) IPv4 source address used to initiate connection. Value: an IPv4 address.
- `authentication_radius_timeout` (Number) Timeout in seconds to wait response from RADIUS server. Value: 1 to 60. VyOS default: `3`.
- `client_ip_pools` (Map of Object) Client IP pool. Map key: a name with letters, digits, `-`, `_`, `.` and `+`. See the [nested schema](#nested--client_ip_pools).
- `client_ipv6_pools` (Map of Object) Pool of client IPv6 addresses. Map key: a name with letters, digits, `-`, `_`, `.` and `+`. See the [nested schema](#nested--client_ipv6_pools).
- `default_ipv6_pool` (String) Default client IPv6 pool name. Value: a name with letters, digits, `-`, `_`, `.` and `+`.
- `default_pool` (String) Default client IP pool name. Value: a name with letters, digits, `-`, `_`, `.` and `+`.
- `description` (String) Description. Value: a text with a maximum of 255 characters.
- `extended_scripts_on_change` (String) Script to run when session interface changed by RADIUS CoA handling.
- `extended_scripts_on_down` (String) Script to run when session interface going to terminate.
- `extended_scripts_on_pre_up` (String) Script to run before session interface comes up.
- `extended_scripts_on_up` (String) Script to run when session interface is completely configured and started.
- `gateway_address` (String) Gateway IP address. Value: an IPv4 address.
- `host_name` (String) Only allow connection to specified host with the same TLS SNI. Value: a host name with letters, digits, `-` and `.`.
- `limits_burst` (String) Burst count.
- `limits_connection_limit` (String) Acceptable rate of connections (e.g. 1/min, 60/sec). Value: a rate, for example `10/min` or `5/sec`.
- `limits_timeout` (String) Timeout in seconds.
- `log_level` (Number) Specifies log level. Value: 0 to 5. VyOS default: `3`.
- `max_concurrent_sessions` (String) Maximum number of concurrent session start attempts.
- `mtu` (Number) Maximum Transmission Unit (MTU). Value: 68 to 1500. VyOS default: `1500`.
- `name_servers` (List of String) Domain Name Servers (DNS) addresses. Value: an IP address.
- `port` (Number) Port number used by connection. Value: 1 to 65535. VyOS default: `443`.
- `ppp_options_disable_ccp` (Boolean) Disable Compression Control Protocol (CCP).
- `ppp_options_interface_cache` (Number) PPP interface cache. Value: 1 to 256000.
- `ppp_options_ipv4` (String) IPv4 (IPCP) negotiation algorithm. Values: `deny`, `allow`, `prefer` or `require`.
- `ppp_options_ipv6` (String) IPv6 (IPCP6) negotiation algorithm. Values: `deny`, `allow`, `prefer` or `require`. VyOS default: `deny`.
- `ppp_options_ipv6_accept_peer_interface_id` (Boolean) Accept peer interface identifier.
- `ppp_options_ipv6_interface_id` (String) Fixed or random interface identifier for IPv6. Value: `random` or an identifier, for example `0:0:0:1`.
- `ppp_options_ipv6_peer_interface_id` (String) Peer interface identifier for IPv6. Value: `random`, `calling-sid`, `ipv4-addr` or an identifier, for example `0:0:0:1`.
- `ppp_options_lcp_echo_failure` (String) Maximum number of Echo-Requests may be sent without valid reply. VyOS default: `3`.
- `ppp_options_lcp_echo_interval` (String) LCP echo-requests/sec. VyOS default: `30`.
- `ppp_options_lcp_echo_timeout` (String) Timeout in seconds to wait for any peer activity. If this option specified it turns on adaptive lcp echo functionality and "lcp-echo-failure" is not used. VyOS default: `0`.
- `ppp_options_min_mtu` (Number) Minimum acceptable MTU (68-65535). Value: 68 to 65535.
- `ppp_options_mppe` (String) Specifies mppe negotiation preferences. Values: `require`, `prefer` or `deny`. VyOS default: `prefer`.
- `ppp_options_mru` (Number) Preferred MRU (68-65535). Value: 68 to 65535.
- `shaper_fwmark` (Number) Firewall mark value for traffic that excludes from shaping. Value: 1 to 2147483647.
- `snmp_master_agent` (Boolean) Enable SNMP master agent mode.
- `thread_count` (String) Number of working threads. VyOS default: `all`.
- `wins_servers` (Set of String) Windows Internet Name Service (WINS) servers propagated to client. Value: an IPv4 address.

<a id="nested--authentication_local_users"></a>
### Nested schema for `authentication_local_users.<key>`

Optional:

- `disable` (Boolean) Disable instance.
- `password` (String, Sensitive) Password for authentication.
- `rate_limit_download` (Number) Download bandwidth limit in kbits/sec. Value: 1 to 10000000.
- `rate_limit_upload` (Number) Upload bandwidth limit in kbits/sec. Value: 1 to 10000000.
- `static_ip` (String) Static client IP address. Value: an IPv4 address. VyOS default: `*`.

<a id="nested--authentication_radius_servers"></a>
### Nested schema for `authentication_radius_servers.<key>`

Optional:

- `acct_port` (Number) Accounting port. Value: 1 to 65535. VyOS default: `1813`.
- `backup` (Boolean) Use backup server if other servers are not available.
- `disable` (Boolean) Disable instance.
- `disable_accounting` (Boolean) Disable accounting.
- `fail_time` (Number) Mark server unavailable for &lt;n> seconds on failure. Value: 0 to 600. VyOS default: `0`.
- `key` (String, Sensitive) Shared secret key. Value: a text with a maximum of 128 ASCII characters.
- `port` (Number) Port number used by connection. Value: 1 to 65535. VyOS default: `1812`.
- `priority` (Number) Server priority. Value: 1 to 255.

<a id="nested--client_ip_pools"></a>
### Nested schema for `client_ip_pools.<key>`

Optional:

- `next_pool` (String) Next pool name. Value: a name with letters, digits, `-`, `_`, `.` and `+`.
- `ranges` (Set of String) Range of IP addresses.

<a id="nested--client_ipv6_pools"></a>
### Nested schema for `client_ipv6_pools.<key>`

Optional:

- `delegates` (Map of Object) Subnet used to delegate prefix through DHCPv6-PD (RFC3633). Map key: an IPv6 network, for example `2001:db8::/32`. See the [nested schema](#nested--client_ipv6_pools--delegates).
- `prefixes` (Map of Object) Pool of addresses used to assign to clients. Map key: an IPv6 network, for example `2001:db8::/32`. See the [nested schema](#nested--client_ipv6_pools--prefixes).

<a id="nested--client_ipv6_pools--delegates"></a>
### Nested schema for `client_ipv6_pools.<key>.delegates.<key>`

Optional:

- `delegation_prefix` (Number) Prefix length delegated to client. Value: 32 to 64.

<a id="nested--client_ipv6_pools--prefixes"></a>
### Nested schema for `client_ipv6_pools.<key>.prefixes.<key>`

Optional:

- `mask` (Number) Prefix length used for individual client. Value: 48 to 128. VyOS default: `64`.

## Import

The ID is always `vpn sstp`.

```bash
tofu import vyos_sstp.main 'vpn sstp'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_sstp.main
  id = "vpn sstp"
}
```

## Related documents

- [`vyos_pki_certificate`](vyos_pki_certificate.md)
- [`vyos_openconnect`](vyos_openconnect.md)
