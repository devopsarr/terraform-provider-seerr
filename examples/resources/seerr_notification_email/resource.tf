resource "seerr_notification_email" "example" {
  email_from         = "seerr@example.com"
  sender_name        = "Seerr"
  smtp_host          = "smtp.example.com"
  smtp_port          = 587
  auth_user          = "seerr"
  auth_pass          = "secret"
  notification_types = 4094
}
