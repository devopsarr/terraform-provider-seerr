resource "seerr_user" "example" {
  email       = "jane@example.com"
  username    = "jane"
  password    = "change-me"
  permissions = 32
}
