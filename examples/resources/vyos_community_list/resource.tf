resource "vyos_community_list" "blackhole" {
  name = "BLACKHOLE"
  rule = {
    10 = { action = "permit", regex = "65000:666" }
  }
}
