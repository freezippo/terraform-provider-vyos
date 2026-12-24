resource "vyos_ntp" "main" {
  server = {
    "ptbtime1.ptb.de" = { nts = true, prefer = true }
    "pool.ntp.org"    = { pool = true }
  }
  allow_clients    = ["10.0.0.0/16"]
  listen_addresses = ["10.0.0.1"]
}
