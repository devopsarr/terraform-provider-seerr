package provider

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// testAccNotification runs create, update, import and destroy for a notification agent.
// config receives the notification_types value so each step changes the plan.
func testAccNotification(t *testing.T, name string, config func(types int) string, importIgnore ...string) {
	t.Helper()

	address := "seerr_" + name + ".test"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckNotificationDisabled(name),
		Steps: []resource.TestStep{
			{
				Config: config(4),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(address, "enabled", "true"),
					resource.TestCheckResourceAttr(address, "notification_types", "4"),
				),
			},
			{
				Config: config(12),
				Check:  resource.TestCheckResourceAttr(address, "notification_types", "12"),
			},
			{
				ResourceName:            address,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: importIgnore,
			},
		},
	})
}

func testAccCheckNotificationDisabled(name string) resource.TestCheckFunc {
	return func(_ *terraform.State) error {
		agent := strings.TrimPrefix(name, "notification_")

		req, err := http.NewRequest(http.MethodGet, os.Getenv("SEERR_URL")+"/api/v1/settings/notifications/"+agent, nil)
		if err != nil {
			return err
		}

		req.Header.Set("X-Api-Key", os.Getenv("SEERR_API_KEY"))

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		var settings struct {
			Enabled bool `json:"enabled"`
		}

		if err := json.NewDecoder(resp.Body).Decode(&settings); err != nil {
			return err
		}

		if settings.Enabled {
			return fmt.Errorf("%s still enabled after destroy", name)
		}

		return nil
	}
}
