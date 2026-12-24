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
