resource "seerr_notification_gotify" "example" {
  url                = "https://gotify.example.com"
  token              = "app-token"
  notification_types = 4094
}
