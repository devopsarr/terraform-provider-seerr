package provider

import (
	"fmt"
	"testing"
)

func TestAccNotificationWebpushResource(t *testing.T) {
	t.Parallel()

	testAccNotification(t, "notification_webpush", func(types int) string {
		return fmt.Sprintf(`
resource "seerr_notification_webpush" "test" {
  notification_types = %d
}
`, types)
	})
}
