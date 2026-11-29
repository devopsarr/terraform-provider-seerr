package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccSettingsMainDataSource(t *testing.T) {
	t.Parallel()

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccSettingsMainDataSourceConfig,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.seerr_settings_main.test", "id", "settings_main"),
					resource.TestCheckResourceAttr("data.seerr_settings_main.test", "application_title", "Seerr"),
					resource.TestCheckResourceAttr("data.seerr_settings_main.test", "media_server_type", "2"),
				),
			},
		},
	})
}

const testAccSettingsMainDataSourceConfig = `
data "seerr_settings_main" "test" {
}
`
