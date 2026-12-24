resource "vyos_ipsec_ike_group" "modern" {
  name         = "IKE-MODERN"
  key_exchange = "ikev2"
  lifetime     = 28800

  dead_peer_detection = { action = "restart", interval = 15, timeout = 60 }

  proposal = {
    10 = { encryption = "aes256gcm128", hash = "sha256", dh_group = 19, prf = "prfsha256" }
    20 = { encryption = "aes256", hash = "sha256", dh_group = 14 }
  }
}
