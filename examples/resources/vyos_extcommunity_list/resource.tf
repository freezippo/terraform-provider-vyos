resource "vyos_extcommunity_list" "customer" {
  name = "CUSTOMER-RT"
  rule = {
    10 = { action = "permit", regex = "65000:100" }
  }
}
