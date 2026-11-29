package provider

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func TestAccUserResource(t *testing.T) {
	t.Parallel()

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckUserDestroy,
		Steps: []resource.TestStep{
			// Create with default permissions
			{
				Config: testAccUserResourceConfig("tf-user", "Sup3rS3cret!", "null"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("seerr_user.test", "id"),
					resource.TestCheckResourceAttr("seerr_user.test", "email", "tf-acc-user@example.com"),
					resource.TestCheckResourceAttr("seerr_user.test", "username", "tf-user"),
					resource.TestCheckResourceAttrSet("seerr_user.test", "permissions"),
					testAccCheckAdminIntact(t),
				),
			},
			// Update username, password and permissions (REQUEST)
			{
				Config: testAccUserResourceConfig("tf-user-updated", "N3wS3cret!", "32"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("seerr_user.test", "username", "tf-user-updated"),
					resource.TestCheckResourceAttr("seerr_user.test", "permissions", "32"),
					testAccCheckAdminIntact(t),
				),
			},
			// ImportState testing
			{
				ResourceName:            "seerr_user.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password"},
			},
		},
	})
}

func testAccUserResourceConfig(username, password, permissions string) string {
	return fmt.Sprintf(`
resource "seerr_user" "test" {
  email       = "tf-acc-user@example.com"
  username    = "%s"
  password    = "%s"
  permissions = %s
}
`, username, password, permissions)
}

func testAccCheckAdminIntact(t *testing.T) resource.TestCheckFunc {
	t.Helper()

	return func(_ *terraform.State) error {
		testAccCheckAdmin(t)

		return nil
	}
}

func testAccCheckUserDestroy(s *terraform.State) error {
	client, auth := testAccClient()

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "seerr_user" {
			continue
		}

		id, err := strconv.ParseFloat(rs.Primary.ID, 32)
		if err != nil {
			return err
		}

		_, httpResp, err := client.UsersAPI.GetUserByUserId(auth, float32(id)).Execute()
		if err == nil || httpResp == nil || httpResp.StatusCode != 404 {
			return fmt.Errorf("user %s still exists", rs.Primary.ID)
		}
	}

	return nil
}
