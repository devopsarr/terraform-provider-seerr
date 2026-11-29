resource "seerr_notification_slack" "example" {
  webhook_url        = "https://hooks.slack.com/services/T000/B000/XXX"
  notification_types = 4094
}
