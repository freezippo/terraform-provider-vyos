---
page_title: "vyos_haproxy Resource"
subcategory: "Load balancing"
description: |-
  Configures a reverse proxy for HTTP and TCP with HAProxy.
---

<!-- cmd/gen makes this file from schema/docs.yaml, the schema and the example. Do not change it. -->

# vyos_haproxy

Configures a reverse proxy for HTTP and TCP with HAProxy. It can do the TLS encryption and examines the servers.

VyOS path: `load-balancing haproxy`

> **Warning:** VyOS Stream 2026.03 examines the port on all addresses, also if you set `listen_addresses`. Thus a service on port 443 conflicts with the HTTPS API of the router. Move the API to a different port first, for example with `set service https port 8443` on the router, and write this port in the `url` of the provider.

## Example Usage

```hcl
# HTTPS with TLS termination on the router, and a redirect from HTTP.
resource "vyos_pki_certificate" "web" {
  name        = "web"
  certificate = replace(file("server.pem"), "/-----[^-]+-----|\\s/", "")
  private_key = var.private_key
}

resource "vyos_haproxy" "main" {
  services = {
    web = {
      listen_addresses       = { "203.0.113.2" = {} }
      port                   = 443
      mode                   = "http"
      ssl_certificates       = [vyos_pki_certificate.web.name]
      redirect_http_to_https = true
      backends               = ["web"]
      rules = {
        10 = { domain_names = ["api.example.com"], set_backend = "api" }
      }
    }
  }

  backends = {
    web = {
      mode       = "http"
      balance    = "round-robin"
      http_check = { method = "get", uri = "/health" }
      servers = {
        web1 = { address = "10.0.0.81", port = 80, check = {} }
        web2 = { address = "10.0.0.82", port = 80, check = {} }
      }
    }
    api = {
      mode    = "http"
      servers = { api1 = { address = "10.0.0.90", port = 8080, check = {} } }
    }
  }
}
```

Declare `var.private_key` as an input variable with `sensitive = true`. Do not write secrets in the configuration.

## Dependencies

VyOS needs these items first. Refer to them, or write `depends_on`:

- The PKI resources, if you use TLS, and the interface with the listen address

## Notes

- A router has only one resource of this type.
- This resource contains all backends and services, because VyOS examines them together. Write the names of the backends as text.

## Schema

### Required

- `backends` (Map of Object) Backend name. See the [nested schema](#nested--backends).
- `services` (Map of Object) Name of the frontend service. See the [nested schema](#nested--services).

### Optional

- `global_parameters_logging_facilities` (Map of Object) Facility for logging. See the [nested schema](#nested--global_parameters_logging_facilities).
- `global_parameters_max_connections` (Number) Maximum allowed connections.
- `global_parameters_ssl_bind_ciphers` (List of String) Cipher algorithms ("cipher suite") used during SSL/TLS handshake for all frontend servers. VyOS default: `ecdhe-ecdsa-aes128-gcm-sha256 ecdhe-rsa-aes128-gcm-sha256 ecdhe-ecdsa-aes256-gcm-sha384 ecdhe-rsa-aes256-gcm-sha384 ecdhe-ecdsa-chacha20-poly1305 ecdhe-rsa-chacha20-poly1305 dhe-rsa-aes128-gcm-sha256 dhe-rsa-aes256-gcm-sha384`.
- `global_parameters_tls_version_min` (String) Specify the minimum required TLS version. VyOS default: `1.3`.
- `timeout_check` (Number) Timeout in seconds for established connections. VyOS default: `5`.
- `timeout_client` (Number) Maximum inactivity time on the client side. VyOS default: `50`.
- `timeout_connect` (Number) Set the maximum time to wait for a connection attempt to a server to succeed. VyOS default: `10`.
- `timeout_server` (Number) Set the maximum inactivity time on the server side. VyOS default: `50`.
- `vrf` (String) VRF instance name.

<a id="nested--backends"></a>
### Nested schema for `backends.<key>`

Required:

- `servers` (Map of Object) Name of the backend server. See the [nested schema](#nested--backends--servers).

Optional:

- `balance` (String) Load-balancing algorithm. VyOS default: `round-robin`.
- `description` (String) Description.
- `health_check` (String) Non HTTP health check options.
- `http_check` (Object) HTTP check of the servers in the backend. See the [nested schema](#nested--backends--http_check).
- `http_response_headers` (Map of Object) Headers that HAProxy adds to the HTTP response. See the [nested schema](#nested--backends--http_response_headers).
- `logging_facilities` (Map of Object) Facility for logging. See the [nested schema](#nested--backends--logging_facilities).
- `mode` (String) Proxy mode. VyOS default: `http`.
- `rules` (Map of Object) Rule number. See the [nested schema](#nested--backends--rules).
- `ssl_ca_certificate` (String) Certificate Authority in PKI configuration.
- `ssl_no_verify` (Boolean) Do not attempt to verify SSL certificates for backend servers.
- `timeout_check` (Number) Timeout in seconds for established connections.
- `timeout_connect` (Number) Set the maximum time to wait for a connection attempt to a server to succeed.
- `timeout_server` (Number) Set the maximum inactivity time on the server side.

<a id="nested--backends--servers"></a>
### Nested schema for `backends.<key>.servers.<key>`

Required:

- `address` (String) Backend server address.
- `port` (Number) Port number used by connection.

Optional:

- `backup` (Boolean) Use backup server if other servers are not available.
- `check` (Object) Examine the server at regular intervals. See the [nested schema](#nested--backends--servers--check).
- `send_proxy` (Boolean) Send a Proxy Protocol version 1 header (text format).
- `send_proxy_v2` (Boolean) Send a Proxy Protocol version 2 header (binary format).

<a id="nested--backends--servers--check"></a>
### Nested schema for `backends.<key>.servers.<key>.check`

Optional:

- `port` (Number) Port number used by connection.

<a id="nested--backends--http_check"></a>
### Nested schema for `backends.<key>.http_check`

Optional:

- `expect_status` (Number) Expected response status code for the health check to pass.
- `expect_string` (String) Expected to be in response body for the health check to pass.
- `method` (String) HTTP method used for health check.
- `uri` (String) URI used for HTTP health check (Example: '/' or '/health').

<a id="nested--backends--http_response_headers"></a>
### Nested schema for `backends.<key>.http_response_headers.<key>`

Optional:

- `value` (String) HTTP header value.

<a id="nested--backends--logging_facilities"></a>
### Nested schema for `backends.<key>.logging_facilities.<key>`

Optional:

- `level` (String) Logging level. VyOS default: `err`.

<a id="nested--backends--rules"></a>
### Nested schema for `backends.<key>.rules.<key>`

Optional:

- `domain_names` (Set of String) Domain name to match.
- `set_redirect_location` (String) Set URL location.
- `set_server` (String) Server name.
- `ssl` (String) SSL match options.
- `url_path_begin` (Set of String) Begin URL match.
- `url_path_end` (Set of String) End URL match.
- `url_path_exact` (Set of String) Exactly URL match.
- `wildcard_domain` (Boolean) Match subdomains of specified domain(s).

<a id="nested--services"></a>
### Nested schema for `services.<key>`

Required:

- `port` (Number) Port number used by connection.

Optional:

- `backends` (List of String) Backend member.
- `description` (String) Description.
- `http_compression_algorithm` (String) Compression algorithm.
- `http_compression_mime_types` (Set of String) MIME types to compress.
- `http_response_headers` (Map of Object) Headers that HAProxy adds to the HTTP response. See the [nested schema](#nested--services--http_response_headers).
- `listen_addresses` (Map of Object) Local address on which the service listens. See the [nested schema](#nested--services--listen_addresses).
- `logging_facilities` (Map of Object) Facility for logging. See the [nested schema](#nested--services--logging_facilities).
- `mode` (String) Proxy mode. VyOS default: `http`.
- `redirect_http_to_https` (Boolean) Redirect HTTP to HTTPS.
- `rules` (Map of Object) Rule number. See the [nested schema](#nested--services--rules).
- `ssl_certificates` (Set of String) Certificate in PKI configuration.
- `tcp_request_inspect_delay` (Number) Set the maximum allowed time to wait for data during content inspection.
- `timeout_client` (Number) Maximum inactivity time on the client side.

<a id="nested--services--http_response_headers"></a>
### Nested schema for `services.<key>.http_response_headers.<key>`

Optional:

- `value` (String) HTTP header value.

<a id="nested--services--listen_addresses"></a>
### Nested schema for `services.<key>.listen_addresses.<key>`

Optional:

- `accept_proxy` (Boolean) Accept PROXY protocol.

<a id="nested--services--logging_facilities"></a>
### Nested schema for `services.<key>.logging_facilities.<key>`

Optional:

- `level` (String) Logging level. VyOS default: `err`.

<a id="nested--services--rules"></a>
### Nested schema for `services.<key>.rules.<key>`

Optional:

- `domain_names` (Set of String) Domain name to match.
- `set_backend` (String) Backend name.
- `set_redirect_location` (String) Set path location.
- `ssl` (String) SSL match options.
- `url_path_begin` (Set of String) Begin URL match.
- `url_path_end` (Set of String) End URL match.
- `url_path_exact` (Set of String) Exactly URL match.
- `wildcard_domain` (Boolean) Match subdomains of specified domain(s).

<a id="nested--global_parameters_logging_facilities"></a>
### Nested schema for `global_parameters_logging_facilities.<key>`

Optional:

- `level` (String) Logging level. VyOS default: `err`.

## Import

The ID is always `load-balancing haproxy`.

```bash
tofu import vyos_haproxy.main 'load-balancing haproxy'
```

As an alternative, write an `import` block. OpenTofu then shows the import in the plan:

```hcl
import {
  to = vyos_haproxy.main
  id = "load-balancing haproxy"
}
```

## Related documents

- [`vyos_pki_certificate`](pki_certificate.md)
- [`vyos_virtual_server`](virtual_server.md)
