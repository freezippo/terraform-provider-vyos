# vyos_firewall_ipv4_ruleset

<!-- cmd/gen makes this file. Do not change it. -->

IPv4 custom firewall.

VyOS path: `firewall ipv4 name {name}`

## Import

```bash
tofu import vyos_firewall_ipv4_ruleset.example '<name>'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `name` | string, required | IPv4 custom firewall. A change replaces the resource. Rule: the pattern ^(?:[a-zA-Z0-9][\w\-\.]\*)$. |
| `default_action` | string | Default-action for rule-set. Rule: the pattern ^(?:(drop\|jump\|reject\|return\|accept\|continue))$. VyOS default: `drop`. |
| `default_jump_target` | string | Set jump target. Action jump must be defined in default-action to use this setting. |
| `default_log` | bool | Log packets hitting default-action. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `rules` | map of objects | IPv4 Firewall custom rule number. Key rule: Firewall rule number must be between 1 and 999999. See the section below. |

### `rules.<key>`

| Attribute | Type | Description |
|---|---|---|
| `action` | string, required | Rule action. Rule: the pattern ^(?:(accept\|continue\|jump\|reject\|return\|drop\|queue\|offload\|synproxy))$. |
| `add_address_to_group_destination_address_address_group` | string | Dynamic address-group. |
| `add_address_to_group_destination_address_timeout` | string | Set timeout. Rule: the pattern ^(?:\d+(s\|m\|h\|d))$. |
| `add_address_to_group_source_address_address_group` | string | Dynamic address-group. |
| `add_address_to_group_source_address_timeout` | string | Set timeout. Rule: the pattern ^(?:\d+(s\|m\|h\|d))$. |
| `connection_mark` | set of string | Connection mark. Rule: the range 0 to 2147483647. |
| `connection_status_nat` | string | NAT connection status. Rule: the pattern ^(?:(destination\|source))$. |
| `conntrack_helper` | set of string | Match related traffic from conntrack helpers. Rule: the pattern ^(?:(ftp\|h323\|pptp\|nfs\|rtsp\|sip\|tftp\|sqlnet))$. |
| `description` | string | Description. Rule: Description too long (limit 255 characters). |
| `destination_address` | string | IP address, subnet, or range. |
| `destination_address_mask` | string | IP mask. Rule: the VyOS format ipv4-address. |
| `destination_fqdn` | string | Fully qualified domain name. Rule: the VyOS format fqdn. |
| `destination_geoip_country_codes` | set of string | GeoIP country code. Rule: the pattern ^(?:^(ad\|ae\|af\|ag\|ai\|al\|am\|ao\|aq\|ar\|as\|at\|au\|aw\|ax\|az\|ba\|bb\|bd\|be\|bf\|bg\|bh\|bi\|bj\|bl\|bm\|bn\|bo\|bq\|br\|bs\|bt\|bv\|bw\|by\|bz\|ca\|cc\|cd\|cf\|cg\|ch\|ci\|ck\|cl\|cm\|cn\|co\|cr\|cu\|cv\|cw\|cx\|cy\|cz\|de\|dj\|dk\|dm\|do\|dz\|ec\|ee\|eg\|eh\|er\|es\|et\|fi\|fj\|fk\|fm\|fo\|fr\|ga\|gb\|gd\|ge\|gf\|gg\|gh\|gi\|gl\|gm\|gn\|gp\|gq\|gr\|gs\|gt\|gu\|gw\|gy\|hk\|hm\|hn\|hr\|ht\|hu\|id\|ie\|il\|im\|in\|io\|iq\|ir\|is\|it\|je\|jm\|jo\|jp\|ke\|kg\|kh\|ki\|km\|kn\|kp\|kr\|kw\|ky\|kz\|la\|lb\|lc\|li\|lk\|lr\|ls\|lt\|lu\|lv\|ly\|ma\|mc\|md\|me\|mf\|mg\|mh\|mk\|ml\|mm\|mn\|mo\|mp\|mq\|mr\|ms\|mt\|mu\|mv\|mw\|mx\|my\|mz\|na\|nc\|ne\|nf\|ng\|ni\|nl\|no\|np\|nr\|nu\|nz\|om\|pa\|pe\|pf\|pg\|ph\|pk\|pl\|pm\|pn\|pr\|ps\|pt\|pw\|py\|qa\|re\|ro\|rs\|ru\|rw\|sa\|sb\|sc\|sd\|se\|sg\|sh\|si\|sj\|sk\|sl\|sm\|sn\|so\|sr\|ss\|st\|sv\|sx\|sy\|sz\|tc\|td\|tf\|tg\|th\|tj\|tk\|tl\|tm\|tn\|to\|tr\|tt\|tv\|tw\|tz\|ua\|ug\|um\|us\|uy\|uz\|va\|vc\|ve\|vg\|vi\|vn\|vu\|wf\|ws\|ye\|yt\|za\|zm\|zw)$)$. |
| `destination_geoip_inverse_match` | bool | Inverse match of country-codes. |
| `destination_group_address_group` | string | Group of addresses. |
| `destination_group_domain_group` | string | Group of domains. |
| `destination_group_dynamic_address_group` | string | Group of dynamic addresses. |
| `destination_group_mac_group` | string | Group of MAC addresses. |
| `destination_group_network_group` | string | Group of networks. |
| `destination_group_port_group` | string | Group of ports. |
| `destination_group_remote_group` | string | Group of addresses from a URL. |
| `destination_mac_address` | string | MAC address. |
| `destination_port` | string | Port. |
| `disable` | bool | Disable instance. |
| `dscp` | set of string | DSCP value. |
| `dscp_exclude` | set of string | DSCP value not to match. |
| `fragment_match_frag` | bool | Second and further fragments of fragmented packets. |
| `fragment_match_non_frag` | bool | Head fragments or unfragmented packets. |
| `gre_flags_checksum` | object | See the section below. |
| `gre_flags_key` | object | See the section below. |
| `gre_flags_sequence` | object | See the section below. |
| `gre_inner_proto` | string | Protocol in the GRE packet. |
| `gre_key` | string | GRE tunnel key. |
| `gre_version` | string | GRE version: gre or pptp. |
| `icmp_code` | number | ICMP code. Rule: the range 0 to 255. |
| `icmp_type` | number | ICMP type. Rule: the range 0 to 255. |
| `icmp_type_name` | string | ICMP type-name. Rule: the pattern ^(?:(echo-reply\|destination-unreachable\|source-quench\|redirect\|echo-request\|router-advertisement\|router-solicitation\|time-exceeded\|parameter-problem\|timestamp-request\|timestamp-reply\|info-request\|info-reply\|address-mask-request\|address-mask-reply))$. |
| `inbound_interface_group` | string | Match interface-group. |
| `inbound_interface_name` | string | Match interface. Rule: the pattern ^(?:(\!?)(bond\|br\|dum\|en\|ersp\|eth\|gnv\|ifb\|ipoe\|lan\|l2tp\|l2tpeth\|macsec\|peth\|ppp\|pppoe\|pptp\|sstp\|tun\|veth\|vti\|vtun\|vxlan\|wg\|wlan\|wwan)([0-9]?)(\\*?)(.+)?\|(\!?)lo)$ or the VyOS format vrf-name. |
| `ipsec_match_ipsec_in` | bool | Match packets that arrived through IPsec. |
| `ipsec_match_ipsec_out` | bool | Match packets that leave through IPsec. |
| `ipsec_match_none_in` | bool | Match packets that did not arrive through IPsec. |
| `ipsec_match_none_out` | bool | Match packets that do not leave through IPsec. |
| `jump_target` | string | Set jump target. Action jump must be defined to use this setting. |
| `limit_burst` | number | Maximum number of packets to allow in excess of rate. Rule: the range 0 to 4294967295. |
| `limit_rate` | string | Maximum average matching rate. Rule: the pattern ^(?:\d+/(second\|minute\|hour\|day))$. |
| `log` | bool | Log packets hitting this rule. |
| `log_options_group` | number | Set log group. Rule: the range 0 to 65535. |
| `log_options_level` | string | Set log-level. Rule: level must be alert, crit, debug, emerg, err, info, notice or warn. |
| `log_options_queue_threshold` | number | Number of packets to queue inside the kernel before sending them to userspace. Rule: the range 0 to 65535. |
| `log_options_snapshot_length` | number | Length of packet payload to include in netlink message. Rule: the range 0 to 9000. |
| `mark` | string | Firewall mark. |
| `offload_target` | string | Set flowtable offload target. Action offload must be defined to use this setting. |
| `outbound_interface_group` | string | Match interface-group. |
| `outbound_interface_name` | string | Match interface. Rule: the pattern ^(?:(\!?)(bond\|br\|dum\|en\|ersp\|eth\|gnv\|ifb\|ipoe\|lan\|l2tp\|l2tpeth\|macsec\|peth\|ppp\|pppoe\|pptp\|sstp\|tun\|veth\|vti\|vtun\|vxlan\|wg\|wlan\|wwan)([0-9]?)(\\*?)(.+)?\|(\!?)lo)$ or the VyOS format vrf-name. |
| `packet_length` | set of string | Payload size in bytes, including header and data to match. |
| `packet_length_exclude` | set of string | Payload size in bytes, including header and data not to match. |
| `packet_type` | string | Packet type. Rule: the pattern ^(?:(broadcast\|host\|multicast\|other))$. |
| `protocol` | string | Protocol to match (protocol name, number, or "all"). |
| `queue` | string | Queue target to use. Action queue must be defined to use this setting. |
| `queue_options` | set of string | Options used for queue target. Action queue must be defined to use this setting. Rule: the pattern ^(?:(bypass\|fanout))$. |
| `recent_count` | number | Source addresses seen more than N times. Rule: the range 1 to 255. |
| `recent_time` | string | Source addresses seen in the last second/minute/hour. Rule: the pattern ^(?:(second\|minute\|hour))$. |
| `set_connection_mark` | string | Set the connection mark. |
| `set_dscp` | string | Set the DSCP value. |
| `set_mark` | string | Set the packet mark. |
| `set_tcp_mss` | string | Set the TCP maximum segment size. |
| `set_ttl` | string | Set the TTL. |
| `source_address` | string | IP address, subnet, or range. |
| `source_address_mask` | string | IP mask. Rule: the VyOS format ipv4-address. |
| `source_fqdn` | string | Fully qualified domain name. Rule: the VyOS format fqdn. |
| `source_geoip_country_codes` | set of string | GeoIP country code. Rule: the pattern ^(?:^(ad\|ae\|af\|ag\|ai\|al\|am\|ao\|aq\|ar\|as\|at\|au\|aw\|ax\|az\|ba\|bb\|bd\|be\|bf\|bg\|bh\|bi\|bj\|bl\|bm\|bn\|bo\|bq\|br\|bs\|bt\|bv\|bw\|by\|bz\|ca\|cc\|cd\|cf\|cg\|ch\|ci\|ck\|cl\|cm\|cn\|co\|cr\|cu\|cv\|cw\|cx\|cy\|cz\|de\|dj\|dk\|dm\|do\|dz\|ec\|ee\|eg\|eh\|er\|es\|et\|fi\|fj\|fk\|fm\|fo\|fr\|ga\|gb\|gd\|ge\|gf\|gg\|gh\|gi\|gl\|gm\|gn\|gp\|gq\|gr\|gs\|gt\|gu\|gw\|gy\|hk\|hm\|hn\|hr\|ht\|hu\|id\|ie\|il\|im\|in\|io\|iq\|ir\|is\|it\|je\|jm\|jo\|jp\|ke\|kg\|kh\|ki\|km\|kn\|kp\|kr\|kw\|ky\|kz\|la\|lb\|lc\|li\|lk\|lr\|ls\|lt\|lu\|lv\|ly\|ma\|mc\|md\|me\|mf\|mg\|mh\|mk\|ml\|mm\|mn\|mo\|mp\|mq\|mr\|ms\|mt\|mu\|mv\|mw\|mx\|my\|mz\|na\|nc\|ne\|nf\|ng\|ni\|nl\|no\|np\|nr\|nu\|nz\|om\|pa\|pe\|pf\|pg\|ph\|pk\|pl\|pm\|pn\|pr\|ps\|pt\|pw\|py\|qa\|re\|ro\|rs\|ru\|rw\|sa\|sb\|sc\|sd\|se\|sg\|sh\|si\|sj\|sk\|sl\|sm\|sn\|so\|sr\|ss\|st\|sv\|sx\|sy\|sz\|tc\|td\|tf\|tg\|th\|tj\|tk\|tl\|tm\|tn\|to\|tr\|tt\|tv\|tw\|tz\|ua\|ug\|um\|us\|uy\|uz\|va\|vc\|ve\|vg\|vi\|vn\|vu\|wf\|ws\|ye\|yt\|za\|zm\|zw)$)$. |
| `source_geoip_inverse_match` | bool | Inverse match of country-codes. |
| `source_group_address_group` | string | Group of addresses. |
| `source_group_domain_group` | string | Group of domains. |
| `source_group_dynamic_address_group` | string | Group of dynamic addresses. |
| `source_group_mac_group` | string | Group of MAC addresses. |
| `source_group_network_group` | string | Group of networks. |
| `source_group_port_group` | string | Group of ports. |
| `source_group_remote_group` | string | Group of addresses from a URL. |
| `source_mac_address` | string | MAC address. |
| `source_port` | string | Port. |
| `states` | set of string | Session state. Rule: the pattern ^(?:(established\|invalid\|new\|related))$. |
| `synproxy_tcp` | object | TCP synproxy options. See the section below. |
| `tcp_flags_ack` | bool | Acknowledge flag. |
| `tcp_flags_cwr` | bool | Congestion Window Reduced flag. |
| `tcp_flags_ecn` | bool | Explicit Congestion Notification flag. |
| `tcp_flags_fin` | bool | Finish flag. |
| `tcp_flags_not_ack` | bool | Acknowledge flag. |
| `tcp_flags_not_cwr` | bool | Congestion Window Reduced flag. |
| `tcp_flags_not_ecn` | bool | Explicit Congestion Notification flag. |
| `tcp_flags_not_fin` | bool | Finish flag. |
| `tcp_flags_not_psh` | bool | Push flag. |
| `tcp_flags_not_rst` | bool | Reset flag. |
| `tcp_flags_not_syn` | bool | Synchronise flag. |
| `tcp_flags_not_urg` | bool | Urgent flag. |
| `tcp_flags_psh` | bool | Push flag. |
| `tcp_flags_rst` | bool | Reset flag. |
| `tcp_flags_syn` | bool | Synchronise flag. |
| `tcp_flags_urg` | bool | Urgent flag. |
| `tcp_mss` | string | Maximum segment size (MSS). |
| `time_startdate` | string | Date to start matching rule. Rule: the pattern ^(?:(\d{4}\-\d{2}\-\d{2}))$. |
| `time_starttime` | string | Time of day to start matching rule. Rule: the pattern ^(?:([0-2][0-9](\:[0-5][0-9]){1,2}))$. |
| `time_stopdate` | string | Date to stop matching rule. Rule: the pattern ^(?:(\d{4}\-\d{2}\-\d{2}))$. |
| `time_stoptime` | string | Time of day to stop matching rule. Rule: the pattern ^(?:([0-2][0-9](\:[0-5][0-9]){1,2}))$. |
| `time_weekdays` | string | Comma separated weekdays to match rule on. |
| `ttl_eq` | number | Match on equal value. Rule: the range 0 to 255. |
| `ttl_gt` | number | Match on greater then value. Rule: the range 0 to 255. |
| `ttl_lt` | number | Match on less then value. Rule: the range 0 to 255. |

### `rules.<key>.gre_flags_checksum`

| Attribute | Type | Description |
|---|---|---|
| `unset` | bool | The flag must not be set. |

### `rules.<key>.gre_flags_key`

| Attribute | Type | Description |
|---|---|---|
| `unset` | bool | The flag must not be set. |

### `rules.<key>.gre_flags_sequence`

| Attribute | Type | Description |
|---|---|---|
| `unset` | bool | The flag must not be set. |

### `rules.<key>.synproxy_tcp`

| Attribute | Type | Description |
|---|---|---|
| `mss` | number | TCP Maximum segment size. Rule: the range 501 to 65535. |
| `window_scale` | number | TCP window scale for synproxy connections. Rule: the range 1 to 14. |
