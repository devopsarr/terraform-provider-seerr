package provider

import (
	"fmt"
	"testing"
)

func TestAccNotificationNtfyResource(t *testing.T) {
	t.Parallel()

	testAccNotification(t, "notification_ntfy", func(types int) string {
		return fmt.Sprintf(`
resource "seerr_notification_ntfy" "test" {
  url   = "https://ntfy.sh"
  topic = "seerr-tf-acc"
  notification_types = %d
}
`, types)
	})
}
