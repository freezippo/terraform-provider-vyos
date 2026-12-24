resource "vyos_access_list6" "management" {
  name = "MANAGEMENT6"
  rule = {
    10 = { action = "permit", source_network = "2001:db8:0:1::/64" }
    20 = { action = "deny", source_any = true }
  }
}
