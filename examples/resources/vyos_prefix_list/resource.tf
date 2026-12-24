resource "vyos_prefix_list" "import" {
  name        = "IMPORT"
  description = "Accept prefixes from /8 to /24, but no private networks"
  rule = {
    10 = { action = "deny", prefix = "10.0.0.0/8", le = 32 }
    20 = { action = "permit", prefix = "0.0.0.0/0", ge = 8, le = 24 }
  }
}
