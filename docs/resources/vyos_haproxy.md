# vyos_haproxy

<!-- cmd/gen makes this file. Do not change it. -->

VyOS path: `load-balancing haproxy`

## Import

```bash
tofu import vyos_haproxy.example 'load-balancing haproxy'
```

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `backends` | map of objects, required | See the section below. |
| `global_parameters_logging_facilities` | map of objects | See the section below. |
| `global_parameters_max_connections` | number | Maximum allowed connections. |
| `global_parameters_ssl_bind_ciphers` | list of string | Cipher algorithms ("cipher suite") used during SSL/TLS handshake for all frontend servers. VyOS default: `ecdhe-ecdsa-aes128-gcm-sha256 ecdhe-rsa-aes128-gcm-sha256 ecdhe-ecdsa-aes256-gcm-sha384 ecdhe-rsa-aes256-gcm-sha384 ecdhe-ecdsa-chacha20-poly1305 ecdhe-rsa-chacha20-poly1305 dhe-rsa-aes128-gcm-sha256 dhe-rsa-aes256-gcm-sha384`. |
| `global_parameters_tls_version_min` | string | Specify the minimum required TLS version. VyOS default: `1.3`. |
| `services` | map of objects, required | See the section below. |
| `timeout_check` | number | Timeout in seconds for established connections. VyOS default: `5`. |
| `timeout_client` | number | Maximum inactivity time on the client side. VyOS default: `50`. |
| `timeout_connect` | number | Set the maximum time to wait for a connection attempt to a server to succeed. VyOS default: `10`. |
| `timeout_server` | number | Set the maximum inactivity time on the server side. VyOS default: `50`. |
| `vrf` | string | VRF instance name. |

### `backends.<key>`

| Attribute | Type | Description |
|---|---|---|
| `balance` | string | Load-balancing algorithm. VyOS default: `round-robin`. |
| `description` | string | Description. |
| `health_check` | string | Non HTTP health check options. |
| `http_check` | object | See the section below. |
| `http_response_headers` | map of objects | See the section below. |
| `logging_facilities` | map of objects | See the section below. |
| `mode` | string | Proxy mode. VyOS default: `http`. |
| `rules` | map of objects | See the section below. |
| `servers` | map of objects, required | See the section below. |
| `ssl_ca_certificate` | string | Certificate Authority in PKI configuration. |
| `ssl_no_verify` | bool | Do not attempt to verify SSL certificates for backend servers. |
| `timeout_check` | number | Timeout in seconds for established connections. |
| `timeout_connect` | number | Set the maximum time to wait for a connection attempt to a server to succeed. |
| `timeout_server` | number | Set the maximum inactivity time on the server side. |

### `backends.<key>.http_check`

| Attribute | Type | Description |
|---|---|---|
| `expect_status` | number | Expected response status code for the health check to pass. |
| `expect_string` | string | Expected to be in response body for the health check to pass. |
| `method` | string | HTTP method used for health check. |
| `uri` | string | URI used for HTTP health check (Example: '/' or '/health'). |

### `backends.<key>.http_response_headers.<key>`

| Attribute | Type | Description |
|---|---|---|
| `value` | string | HTTP header value. |

### `backends.<key>.logging_facilities.<key>`

| Attribute | Type | Description |
|---|---|---|
| `level` | string | Logging level. VyOS default: `err`. |

### `backends.<key>.rules.<key>`

| Attribute | Type | Description |
|---|---|---|
| `domain_names` | set of string | Domain name to match. |
| `set_redirect_location` | string | Set URL location. |
| `set_server` | string | Server name. |
| `ssl` | string | SSL match options. |
| `url_path_begin` | set of string | Begin URL match. |
| `url_path_end` | set of string | End URL match. |
| `url_path_exact` | set of string | Exactly URL match. |
| `wildcard_domain` | bool | Match subdomains of specified domain(s). |

### `backends.<key>.servers.<key>`

| Attribute | Type | Description |
|---|---|---|
| `address` | string, required | Backend server address. |
| `backup` | bool | Use backup server if other servers are not available. |
| `check` | object | See the section below. |
| `port` | number, required | Port number used by connection. |
| `send_proxy` | bool | Send a Proxy Protocol version 1 header (text format). |
| `send_proxy_v2` | bool | Send a Proxy Protocol version 2 header (binary format). |

### `backends.<key>.servers.<key>.check`

| Attribute | Type | Description |
|---|---|---|
| `port` | number | Port number used by connection. |

### `global_parameters_logging_facilities.<key>`

| Attribute | Type | Description |
|---|---|---|
| `level` | string | Logging level. VyOS default: `err`. |

### `services.<key>`

| Attribute | Type | Description |
|---|---|---|
| `backends` | list of string | Backend member. |
| `description` | string | Description. |
| `http_compression_algorithm` | string | Compression algorithm. |
| `http_compression_mime_types` | set of string | MIME types to compress. |
| `http_response_headers` | map of objects | See the section below. |
| `listen_addresses` | map of objects | See the section below. |
| `logging_facilities` | map of objects | See the section below. |
| `mode` | string | Proxy mode. VyOS default: `http`. |
| `port` | number, required | Port number used by connection. |
| `redirect_http_to_https` | bool | Redirect HTTP to HTTPS. |
| `rules` | map of objects | See the section below. |
| `ssl_certificates` | set of string | Certificate in PKI configuration. |
| `tcp_request_inspect_delay` | number | Set the maximum allowed time to wait for data during content inspection. |
| `timeout_client` | number | Maximum inactivity time on the client side. |

### `services.<key>.http_response_headers.<key>`

| Attribute | Type | Description |
|---|---|---|
| `value` | string | HTTP header value. |

### `services.<key>.listen_addresses.<key>`

| Attribute | Type | Description |
|---|---|---|
| `accept_proxy` | bool | Accept PROXY protocol. |

### `services.<key>.logging_facilities.<key>`

| Attribute | Type | Description |
|---|---|---|
| `level` | string | Logging level. VyOS default: `err`. |

### `services.<key>.rules.<key>`

| Attribute | Type | Description |
|---|---|---|
| `domain_names` | set of string | Domain name to match. |
| `set_backend` | string | Backend name. |
| `set_redirect_location` | string | Set path location. |
| `ssl` | string | SSL match options. |
| `url_path_begin` | set of string | Begin URL match. |
| `url_path_end` | set of string | End URL match. |
| `url_path_exact` | set of string | Exactly URL match. |
| `wildcard_domain` | bool | Match subdomains of specified domain(s). |
