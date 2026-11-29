package provider

import (
	"fmt"
	"testing"
)

func TestAccNotificationPushoverResource(t *testing.T) {
	t.Parallel()

	testAccNotification(t, "notification_pushover", func(types int) string {
		return fmt.Sprintf(`
resource "seerr_notification_pushover" "test" {
  access_token = "azGDORePK8gMaC0QOYAMyEEuzJnyUi"
  user_token   = "uQiRzpo4DXghDmr9QzzfQu27cmVRsG"
  notification_types = %d
}
`, types)
	})
}
