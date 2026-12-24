resource "vyos_dns_forwarding" "main" {
  listen_addresses = ["10.0.0.1"]
  allow_from       = ["10.0.0.0/16"]
  cache_size       = 10000
  name_server      = { "9.9.9.9" = {}, "149.112.112.112" = {} }

  # Send the questions about the internal domain to a different server.
  domain = {
    "corp.example.com" = { name_server = { "10.0.0.53" = {} }, recursion_desired = true }
  }

  # Records that this router knows.
  authoritative_domain = {
    "lab.example.com" = {
      records_a     = { nas = { addresses = ["10.0.0.40"] } }
      records_cname = { files = { target = "nas.lab.example.com." } }
    }
  }
}
