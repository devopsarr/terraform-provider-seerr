resource "seerr_notification_telegram" "example" {
  bot_api            = "123456:ABC-DEF"
  chat_id            = "-1001234567890"
  notification_types = 4094
}
