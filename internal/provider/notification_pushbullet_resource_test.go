package provider

import (
	"fmt"
	"testing"
)

func TestAccNotificationPushbulletResource(t *testing.T) {
	t.Parallel()

	testAccNotification(t, "notification_pushbullet", func(types int) string {
		return fmt.Sprintf(`
resource "seerr_notification_pushbullet" "test" {
  access_token = "o.abc123"
  notification_types = %d
}
`, types)
	})
}
