package provider

import (
	"fmt"
	"testing"
)

func TestAccNotificationSlackResource(t *testing.T) {
	t.Parallel()

	testAccNotification(t, "notification_slack", func(types int) string {
		return fmt.Sprintf(`
resource "seerr_notification_slack" "test" {
  webhook_url = "https://hooks.slack.com/services/T000/B000/XXX"
  notification_types = %d
}
`, types)
	})
}
