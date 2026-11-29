package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccUsersDataSource(t *testing.T) {
	t.Parallel()

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccUsersDataSourceConfig,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.seerr_users.test", "id"),
					resource.TestMatchResourceAttr("data.seerr_users.test", "results.0.email", regexp.MustCompile(`.+@.+\..+`)),
				),
			},
		},
	})
}

const testAccUsersDataSourceConfig = `
data "seerr_users" "test" {
}
`
