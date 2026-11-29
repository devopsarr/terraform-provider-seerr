package provider

import (
	"fmt"
	"testing"
)

func TestAccNotificationGotifyResource(t *testing.T) {
	t.Parallel()

	testAccNotification(t, "notification_gotify", func(types int) string {
		return fmt.Sprintf(`
resource "seerr_notification_gotify" "test" {
  url   = "https://gotify.example.com"
  token = "AbCdEf123"
  notification_types = %d
}
`, types)
	})
}
