package provider

import (
	"fmt"
	"testing"
)

func TestAccNotificationTelegramResource(t *testing.T) {
	t.Parallel()

	testAccNotification(t, "notification_telegram", func(types int) string {
		return fmt.Sprintf(`
resource "seerr_notification_telegram" "test" {
  bot_api = "123456:ABC"
  chat_id = "-100123"
  notification_types = %d
}
`, types)
	})
}
