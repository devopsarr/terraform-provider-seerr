package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccRadarrResource(t *testing.T) {
	t.Parallel()

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckArrDestroy("seerr_radarr", false),
		Steps: []resource.TestStep{
			{
				Config: testAccRadarrResourceConfig("Radarr", "released"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("seerr_radarr.test", "id"),
					resource.TestCheckResourceAttr("seerr_radarr.test", "minimum_availability", "released"),
					resource.TestCheckResourceAttr("seerr_radarr.test", "tags.#", "0"),
					testAccCheckArrConnection("seerr_radarr.test", false),
				),
			},
			{
				Config: testAccRadarrResourceConfig("Radarr Main", "inCinemas"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("seerr_radarr.test", "name", "Radarr Main"),
					resource.TestCheckResourceAttr("seerr_radarr.test", "minimum_availability", "inCinemas"),
					testAccCheckArrConnection("seerr_radarr.test", false),
				),
			},
			{
				ResourceName:      "seerr_radarr.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccRadarrResourceConfig(name, availability string) string {
	return fmt.Sprintf(`
resource "seerr_radarr" "test" {
  name                 = "%s"
  hostname             = "radarr"
  port                 = 7878
  api_key              = "%s"
  active_profile_id    = 1
  active_profile_name  = "Any"
  active_directory     = "/movies"
  minimum_availability = "%s"
  is_default           = true
}
`, name, testRadarrAPIKey, availability)
}
