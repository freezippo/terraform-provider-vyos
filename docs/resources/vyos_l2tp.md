# vyos_l2tp

<!-- cmd/gen makes this file. Do not change it. -->

Remote access L2TP VPN.

VyOS path: `vpn l2tp remote-access`

The destroy operation also removes `vpn l2tp`, if it has no other content.

## Import

```bash
tofu import vyos_l2tp.example 'vpn l2tp remote-access'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `authentication_local_users` | map of objects | User name for authentication. See the section below. |
| `authentication_mode` | string | Authentication mode used by this server. Rule: the pattern ^(?:(local\|radius\|noauth))$. VyOS default: `local`. |
| `authentication_protocols` | list of string | Authentication protocol for remote access peer. Rule: the pattern ^(?:(pap\|chap\|mschap\|mschap-v2))$. VyOS default: `pap chap mschap mschap-v2`. |
| `authentication_radius_accounting_interim_interval` | number | Interval in seconds to send accounting information. Rule: Interval value must be between 1 and 3600 seconds. |
| `authentication_radius_acct_interim_jitter` | number | Maximum jitter value in seconds to be applied to accounting information interval. Rule: Jitter value must be between 1 and 60 seconds. |
| `authentication_radius_acct_timeout` | number | Timeout for Interim-Update packets, terminate session afterwards. Rule: Timeout must be between 0 and 60 seconds. VyOS default: `3`. |
| `authentication_radius_dynamic_author_key` | string, sensitive | Shared secret for Dynamic Authorization Extension server. |
| `authentication_radius_dynamic_author_port` | number | Port for Dynamic Authorization Extension server (DM/CoA). Rule: the range 1 to 65535. VyOS default: `1700`. |
| `authentication_radius_dynamic_author_server` | string | IP address for Dynamic Authorization Extension server (DM/CoA). Rule: the VyOS format ipv4-address. |
| `authentication_radius_max_try` | number | Number of tries to send Access-Request/Accounting-Request queries. Rule: Maximum tries must be between 1 and 20. VyOS default: `3`. |
| `authentication_radius_nas_identifier` | string | NAS-Identifier attribute sent to RADIUS. |
| `authentication_radius_nas_ip_address` | string | NAS-IP-Address attribute sent to RADIUS. Rule: the VyOS format ipv4-address. |
| `authentication_radius_preallocate_vif` | bool | Enable attribute NAS-Port-Id in Access-Request. |
| `authentication_radius_rate_limit_attribute` | string | RADIUS attribute that contains rate information. VyOS default: `Filter-Id`. |
| `authentication_radius_rate_limit_enable` | bool | Enable bandwidth shaping via RADIUS. |
| `authentication_radius_rate_limit_multiplier` | string | Shaper multiplier. VyOS default: `1`. |
| `authentication_radius_rate_limit_vendor` | string | Vendor dictionary. |
| `authentication_radius_servers` | map of objects | RADIUS server configuration. Key rule: the VyOS format ipv4-address. See the section below. |
| `authentication_radius_source_address` | string | IPv4 source address used to initiate connection. Rule: the VyOS format ipv4-address. |
| `authentication_radius_timeout` | number | Timeout in seconds to wait response from RADIUS server. Rule: Timeout must be between 1 and 60 seconds. VyOS default: `3`. |
| `client_ip_pools` | map of objects | Client IP pool. Key rule: the pattern ^(?:[-_a-zA-Z0-9][\w\-\.\+]\*)$. See the section below. |
| `client_ipv6_pools` | map of objects | Pool of client IPv6 addresses. Key rule: the pattern ^(?:[-_a-zA-Z0-9][\w\-\.\+]\*)$. See the section below. |
| `default_ipv6_pool` | string | Default client IPv6 pool name. Rule: the pattern ^(?:[-_a-zA-Z0-9][\w\-\.\+]\*)$. |
| `default_pool` | string | Default client IP pool name. Rule: the pattern ^(?:[-_a-zA-Z0-9][\w\-\.\+]\*)$. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `extended_scripts_on_change` | string | Script to run when session interface changed by RADIUS CoA handling. |
| `extended_scripts_on_down` | string | Script to run when session interface going to terminate. |
| `extended_scripts_on_pre_up` | string | Script to run before session interface comes up. |
| `extended_scripts_on_up` | string | Script to run when session interface is completely configured and started. |
| `gateway_address` | string | Gateway IP address. Rule: invalid IPv4 address. |
| `ipsec_settings_authentication_mode` | string | Authentication mode for IPsec. Rule: the pattern ^(?:(pre-shared-secret\|x509))$. |
| `ipsec_settings_authentication_pre_shared_secret` | string, sensitive | Pre-shared secret key. |
| `ipsec_settings_authentication_x509_ca_certificates` | set of string | Certificate Authority chain in PKI configuration. |
| `ipsec_settings_authentication_x509_certificate` | string | Certificate in PKI configuration. |
| `ipsec_settings_authentication_x509_passphrase` | string, sensitive | Private key passphrase. |
| `ipsec_settings_esp_group` | string | Encapsulating Security Payloads (ESP) group name. |
| `ipsec_settings_ike_group` | string | Internet Key Exchange (IKE) group name. |
| `ipsec_settings_ike_lifetime` | number | IKE lifetime. Rule: the range 30 to 86400. VyOS default: `3600`. |
| `ipsec_settings_lifetime` | number | ESP lifetime. Rule: the range 30 to 86400. VyOS default: `3600`. |
| `limits_burst` | string | Burst count. |
| `limits_connection_limit` | string | Acceptable rate of connections (e.g. 1/min, 60/sec). Rule: illegal value. |
| `limits_timeout` | string | Timeout in seconds. |
| `lns_host_name` | string | Sent to the client (LAC) in the Host-Name attribute. Rule: Host-name must be alphanumeric and can contain hyphens. |
| `lns_shared_secret` | string, sensitive | Tunnel password used to authenticate the client (LAC). |
| `log_level` | number | Specifies log level. Rule: the range 0 to 5. VyOS default: `3`. |
| `max_concurrent_sessions` | string | Maximum number of concurrent session start attempts. |
| `mtu` | number | Maximum Transmission Unit (MTU). Rule: the range 128 to 16384. VyOS default: `1436`. |
| `name_servers` | list of string | Domain Name Servers (DNS) addresses. Rule: the VyOS format ip-address. |
| `outside_address` | string | External IP address to which VPN clients will connect. Rule: the VyOS format ipv4-address. |
| `ppp_options_disable_ccp` | bool | Disable Compression Control Protocol (CCP). |
| `ppp_options_interface_cache` | number | PPP interface cache. Rule: the range 1 to 256000. |
| `ppp_options_ipv4` | string | IPv4 (IPCP) negotiation algorithm. Rule: invalid value. |
| `ppp_options_ipv6` | string | IPv6 (IPCP6) negotiation algorithm. Rule: invalid value. VyOS default: `deny`. |
| `ppp_options_ipv6_accept_peer_interface_id` | bool | Accept peer interface identifier. |
| `ppp_options_ipv6_interface_id` | string | Fixed or random interface identifier for IPv6. Rule: the pattern ^(?:(random\|((\d+){1,4}:){3}(\d+){1,4}))$. |
| `ppp_options_ipv6_peer_interface_id` | string | Peer interface identifier for IPv6. Rule: the pattern ^(?:(random\|calling-sid\|ipv4-addr\|((\d+){1,4}:){3}(\d+){1,4}))$. |
| `ppp_options_lcp_echo_failure` | string | Maximum number of Echo-Requests may be sent without valid reply. VyOS default: `3`. |
| `ppp_options_lcp_echo_interval` | string | LCP echo-requests/sec. VyOS default: `30`. |
| `ppp_options_lcp_echo_timeout` | string | Timeout in seconds to wait for any peer activity. If this option specified it turns on adaptive lcp echo functionality and "lcp-echo-failure" is not used. VyOS default: `0`. |
| `ppp_options_min_mtu` | number | Minimum acceptable MTU (68-65535). Rule: the range 68 to 65535. |
| `ppp_options_mppe` | string | Specifies mppe negotiation preferences. Rule: the pattern ^(?:(require\|prefer\|deny))$. VyOS default: `prefer`. |
| `ppp_options_mru` | number | Preferred MRU (68-65535). Rule: the range 68 to 65535. |
| `shaper_fwmark` | number | Firewall mark value for traffic that excludes from shaping. Rule: the range 1 to 2147483647. |
| `snmp_master_agent` | bool | Enable SNMP master agent mode. |
| `thread_count` | string | Number of working threads. VyOS default: `all`. |
| `wins_servers` | set of string | Windows Internet Name Service (WINS) servers propagated to client. Rule: the VyOS format ipv4-address. |

### `authentication_local_users.<key>`

| Attribute | Type | Description |
|---|---|---|
| `disable` | bool | Disable instance. |
| `password` | string, sensitive | Password for authentication. |
| `rate_limit_download` | number | Download bandwidth limit in kbits/sec. Rule: the range 1 to 10000000. |
| `rate_limit_upload` | number | Upload bandwidth limit in kbits/sec. Rule: the range 1 to 10000000. |
| `static_ip` | string | Static client IP address. Rule: the VyOS format ipv4-address. VyOS default: `\*`. |

### `authentication_radius_servers.<key>`

| Attribute | Type | Description |
|---|---|---|
| `acct_port` | number | Accounting port. Rule: the range 1 to 65535. VyOS default: `1813`. |
| `backup` | bool | Use backup server if other servers are not available. |
| `disable` | bool | Disable instance. |
| `disable_accounting` | bool | Disable accounting. |
| `fail_time` | number | Mark server unavailable for &lt;n> seconds on failure. Rule: Fail time must be between 0 and 600 seconds. VyOS default: `0`. |
| `key` | string, sensitive | Shared secret key. Rule: Password must be less then 128 characters. |
| `port` | number | Port number used by connection. Rule: Port number must be in range 1 to 65535. VyOS default: `1812`. |
| `priority` | number | Server priority. Rule: the range 1 to 255. |

### `client_ip_pools.<key>`

| Attribute | Type | Description |
|---|---|---|
| `next_pool` | string | Next pool name. Rule: the pattern ^(?:[-_a-zA-Z0-9][\w\-\.\+]\*)$. |
| `ranges` | set of string | Range of IP addresses. |

### `client_ipv6_pools.<key>`

| Attribute | Type | Description |
|---|---|---|
| `delegates` | map of objects | Subnet used to delegate prefix through DHCPv6-PD (RFC3633). Key rule: the VyOS format ipv6-prefix. See the section below. |
| `prefixes` | map of objects | Pool of addresses used to assign to clients. Key rule: the VyOS format ipv6-prefix. See the section below. |

### `client_ipv6_pools.<key>.delegates.<key>`

| Attribute | Type | Description |
|---|---|---|
| `delegation_prefix` | number | Prefix length delegated to client. Rule: the range 32 to 64. |

### `client_ipv6_pools.<key>.prefixes.<key>`

| Attribute | Type | Description |
|---|---|---|
| `mask` | number | Prefix length used for individual client. Rule: the range 48 to 128. VyOS default: `64`. |
