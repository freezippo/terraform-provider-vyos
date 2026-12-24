resource "vyos_prefix_list6" "own" {
  name = "OWN6"
  rule = {
    10 = { action = "permit", prefix = "2001:db8::/32", le = 48 }
  }
}
