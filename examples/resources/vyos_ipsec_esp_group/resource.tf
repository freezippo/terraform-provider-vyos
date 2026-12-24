resource "vyos_ipsec_esp_group" "modern" {
  name     = "ESP-MODERN"
  lifetime = 3600
  pfs      = "dh-group19"

  proposal = {
    10 = { encryption = "aes256gcm128", hash = "sha256" }
    20 = { encryption = "aes256", hash = "sha256" }
  }
}
