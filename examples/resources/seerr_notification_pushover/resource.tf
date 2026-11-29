resource "seerr_notification_pushover" "example" {
  access_token       = "your-app-token"
  user_token         = "your-user-key"
  notification_types = 4094
}
