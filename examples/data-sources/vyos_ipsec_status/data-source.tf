check "vpn" {
  data "vyos_ipsec_status" "current" {
    wait_for_up = ["site-b"]
    timeout     = "2m"
  }

  assert {
    condition     = data.vyos_ipsec_status.current.peers["site-b"].ike_version == "IKEv2"
    error_message = "The VPN to site B does not use IKEv2."
  }
}
