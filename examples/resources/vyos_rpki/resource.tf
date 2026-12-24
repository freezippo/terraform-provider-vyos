# Two RPKI validators. Use match_rpki in a route map to reject incorrect routes.
resource "vyos_rpki" "main" {
  cache = {
    "10.0.0.30" = { port = 3323, preference = 1 }
    "10.0.0.31" = { port = 3323, preference = 2 }
  }
  polling_period = 300
}

resource "vyos_route_map" "import" {
  name = "IMPORT"
  rule = {
    10 = { action = "deny", match_rpki = "invalid" }
    20 = { action = "permit" }
  }
}
