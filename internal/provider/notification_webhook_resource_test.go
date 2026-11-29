package provider

import (
	"fmt"
	"testing"
)

func TestAccNotificationWebhookResource(t *testing.T) {
	t.Parallel()

	testAccNotification(t, "notification_webhook", func(types int) string {
		return fmt.Sprintf(`
resource "seerr_notification_webhook" "test" {
  webhook_url  = "https://example.com/hook"
  json_payload = jsonencode({ subject = "{{subject}}" })
  notification_types = %d
}
`, types)
	})
}
