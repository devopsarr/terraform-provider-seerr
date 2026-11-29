package provider

import (
	"context"
	"os"
	"testing"

	"github.com/devopsarr/seerr-go/seerr"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

// testAccProtoV6ProviderFactories are used to instantiate a provider during
// acceptance testing. The factory function will be invoked for every Terraform
// CLI command executed to create a provider server to which the CLI can
// reattach.
var testAccProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"seerr": providerserver.NewProtocol6WithError(New("test")()),
}

func testAccPreCheck(t *testing.T) {
	t.Helper()

	if v := os.Getenv("SEERR_URL"); v == "" {
		t.Fatal("SEERR_URL must be set for acceptance tests")
	}

	if v := os.Getenv("SEERR_API_KEY"); v == "" {
		t.Fatal("SEERR_API_KEY must be set for acceptance tests")
	}

	testAccCheckAdmin(t)
}

// Seerr permission bit for ADMIN.
const permissionAdmin = 2

// testAccCheckAdmin fails fast if the API key does not act as the Seerr owner (user 1 with ADMIN).
func testAccCheckAdmin(t *testing.T) {
	t.Helper()

	client, auth := testAccClient()

	me, _, err := client.AuthAPI.GetAuthMe(auth).Execute()
	if err != nil {
		t.Fatalf("unable to read authenticated user, is the Seerr admin bootstrapped? %s", err)
	}

	if me.GetId() != 1 || int(me.GetPermissions())&permissionAdmin == 0 {
		t.Fatalf("API key must belong to the Seerr admin (user 1), got user %d with permissions %v", me.GetId(), me.GetPermissions())
	}
}

func testAccClient() (*seerr.APIClient, context.Context) {
	auth := context.WithValue(context.Background(), seerr.ContextAPIKeys, map[string]seerr.APIKey{
		"apiKey": {Key: os.Getenv("SEERR_API_KEY")},
	})
	auth = context.WithValue(auth, seerr.ContextServerVariables, map[string]string{
		"server": os.Getenv("SEERR_URL"),
	})

	return seerr.NewAPIClient(seerr.NewConfiguration()), auth
}
