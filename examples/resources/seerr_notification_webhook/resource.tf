resource "seerr_notification_webhook" "example" {
  webhook_url        = "https://example.com/hook"
  json_payload       = jsonencode({ subject = "{{subject}}", message = "{{message}}" })
  notification_types = 4094
}
