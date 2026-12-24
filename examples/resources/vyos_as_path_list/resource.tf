resource "vyos_as_path_list" "customer" {
  name = "CUSTOMER"
  rule = {
    10 = { action = "permit", regex = "^65010$", description = "Only routes from the customer" }
  }
}
