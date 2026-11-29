package provider

import (
	"fmt"
	"testing"
)

func TestAccNotificationEmailResource(t *testing.T) {
	t.Parallel()

	testAccNotification(t, "notification_email", func(types int) string {
		return fmt.Sprintf(`
resource "seerr_notification_email" "test" {
  email_from = "seerr@example.com"
  smtp_host  = "smtp.example.com"
  notification_types = %d
}
`, types)
	})
}
