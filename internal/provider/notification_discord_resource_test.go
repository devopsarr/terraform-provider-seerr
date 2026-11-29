package provider

import (
	"fmt"
	"testing"
)

func TestAccNotificationDiscordResource(t *testing.T) {
	t.Parallel()

	testAccNotification(t, "notification_discord", func(types int) string {
		return fmt.Sprintf(`
resource "seerr_notification_discord" "test" {
  webhook_url  = "https://discord.com/api/webhooks/123/abc"
  bot_username = "Seerr"
  notification_types = %d
}
`, types)
	})
}
