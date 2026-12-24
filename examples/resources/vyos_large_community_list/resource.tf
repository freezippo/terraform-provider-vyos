resource "vyos_large_community_list" "region" {
  name = "REGION-EU"
  rule = {
    10 = { action = "permit", regex = "65000:1:.*" }
  }
}
