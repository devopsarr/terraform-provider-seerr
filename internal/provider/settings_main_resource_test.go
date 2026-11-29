package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Not parallel: main settings are a global singleton shared with other tests.
//
//nolint:paralleltest // see above
func TestAccSettingsMainResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccSettingsMainResourceConfig("Seerr TF", true),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("seerr_settings_main.test", "application_title", "Seerr TF"),
					resource.TestCheckResourceAttr("seerr_settings_main.test", "hide_available", "true"),
					resource.TestCheckResourceAttr("seerr_settings_main.test", "media_server_type", "2"),
					resource.TestCheckResourceAttrSet("seerr_settings_main.test", "local_login"),
					testAccCheckAdminIntact(t),
				),
			},
			{
				ResourceName:      "seerr_settings_main.test",
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateId:     "settings_main",
			},
			// Restore defaults for other tests
			{
				Config: testAccSettingsMainResourceConfig("Seerr", false),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("seerr_settings_main.test", "application_title", "Seerr"),
					resource.TestCheckResourceAttr("seerr_settings_main.test", "hide_available", "false"),
					testAccCheckAdminIntact(t),
				),
			},
		},
	})
}

func testAccSettingsMainResourceConfig(title string, hideAvailable bool) string {
	return fmt.Sprintf(`
resource "seerr_settings_main" "test" {
  application_title = "%s"
  hide_available    = %t
}
`, title, hideAvailable)
}
