package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccSonarrResource(t *testing.T) {
	t.Parallel()

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckArrDestroy("seerr_sonarr", true),
		Steps: []resource.TestStep{
			{
				Config: testAccSonarrResourceConfig("Sonarr", "standard"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("seerr_sonarr.test", "id"),
					resource.TestCheckResourceAttr("seerr_sonarr.test", "series_type", "standard"),
					resource.TestCheckResourceAttr("seerr_sonarr.test", "anime_series_type", "anime"),
					resource.TestCheckResourceAttr("seerr_sonarr.test", "monitor_new_items", "all"),
					testAccCheckArrConnection("seerr_sonarr.test", true),
				),
			},
			{
				Config: testAccSonarrResourceConfig("Sonarr Main", "daily"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("seerr_sonarr.test", "name", "Sonarr Main"),
					resource.TestCheckResourceAttr("seerr_sonarr.test", "series_type", "daily"),
					resource.TestCheckResourceAttr("seerr_sonarr.test", "anime_tags.#", "0"),
					testAccCheckArrConnection("seerr_sonarr.test", true),
				),
			},
			{
				ResourceName:      "seerr_sonarr.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccSonarrResourceConfig(name, seriesType string) string {
	return fmt.Sprintf(`
resource "seerr_sonarr" "test" {
  name                  = "%s"
  hostname              = "sonarr"
  port                  = 8989
  api_key               = "%s"
  active_profile_id     = 1
  active_profile_name   = "Any"
  active_directory      = "/tv"
  series_type           = "%s"
  enable_season_folders = true
  is_default            = true
}
`, name, testSonarrAPIKey, seriesType)
}
