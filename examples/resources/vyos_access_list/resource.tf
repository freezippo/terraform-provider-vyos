resource "vyos_access_list" "management" {
  number      = 10
  description = "Management networks"
  rule = {
    10 = { action = "permit", source_network = "10.0.0.0", source_inverse_mask = "0.0.0.255" }
    20 = { action = "deny", source_any = true }
  }
}
