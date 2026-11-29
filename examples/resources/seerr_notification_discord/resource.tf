resource "seerr_notification_discord" "example" {
  webhook_url        = "https://discord.com/api/webhooks/123/abc"
  bot_username       = "Seerr"
  notification_types = 4094
}
