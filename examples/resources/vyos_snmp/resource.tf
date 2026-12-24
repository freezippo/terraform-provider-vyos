resource "vyos_snmp" "main" {
  location         = "Rack 1"
  contact          = "noc@example.com"
  listen_addresses = { "10.0.0.1" = {} }

  # SNMPv3 with encrypted passwords. They are valid only for this engine ID.
  # Use a different engine ID on each router.
  v3_engineid = "000000000000000000000002"

  v3_views  = { all = { oids = { "1" = {} } } }
  v3_groups = { monitoring = { mode = "ro", seclevel = "priv", view = "all" } }
  v3_users = {
    prometheus = {
      group                      = "monitoring"
      auth_type                  = "sha"
      auth_encrypted_password    = var.snmp_auth_key
      privacy_type               = "aes"
      privacy_encrypted_password = var.snmp_privacy_key
    }
  }
}
