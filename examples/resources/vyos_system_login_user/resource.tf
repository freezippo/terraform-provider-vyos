resource "vyos_system_login_user" "alice" {
  name               = "alice"
  full_name          = "Alice Example"
  encrypted_password = var.alice_password_hash # openssl passwd -6

  public_keys = {
    "alice@laptop" = {
      type = "ssh-ed25519"
      key  = "AAAAC3NzaC1lZDI1NTE5AAAAIAABAgMEBQYHCAkKCwwNDg8QERITFBUWFxgZGhscHR4f"
    }
  }
}
