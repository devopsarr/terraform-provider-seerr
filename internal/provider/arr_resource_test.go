package provider

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/devopsarr/seerr-go/seerr"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// Keys match the containers in .github/provider/docker-compose.yml.
const (
	testRadarrAPIKey = "0123456789abcdef0123456789abcdef"
	testSonarrAPIKey = "fedcba9876543210fedcba9876543210"
)

var errArrConnection = errors.New("server connection check failed")

// testAccCheckArrConnection asks Seerr to connect to the server configured in state.
func testAccCheckArrConnection(address string, sonarr bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		rs, ok := s.RootModule().Resources[address]
		if !ok {
			return fmt.Errorf("%w: %s not in state", errArrConnection, address)
		}

		port, err := strconv.ParseFloat(rs.Primary.Attributes["port"], 32)
		if err != nil {
			return err
		}

		request := seerr.NewTestRadarrRequest(rs.Primary.Attributes["hostname"], float32(port), rs.Primary.Attributes["api_key"], false)
		client, auth := testAccClient()

		var response *seerr.TestRadarr2XXResponse
		if sonarr {
			response, _, err = client.SettingsAPI.TestSonarr(auth).TestRadarrRequest(*request).Execute()
		} else {
			response, _, err = client.SettingsAPI.TestRadarr(auth).TestRadarrRequest(*request).Execute()
		}

		if err != nil {
			return fmt.Errorf("%w: %w", errArrConnection, err)
		}

		if len(response.GetProfiles()) == 0 {
			return fmt.Errorf("%w: no quality profiles returned", errArrConnection)
		}

		return nil
	}
}

func testAccCheckArrDestroy(resourceType string, sonarr bool) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		client, auth := testAccClient()

		var ids []int64

		if sonarr {
			list, _, err := client.SettingsAPI.ListSonarr(auth).Execute()
			if err != nil {
				return err
			}

			for _, v := range list {
				ids = append(ids, int64(v.GetId()))
			}
		} else {
			list, _, err := client.SettingsAPI.ListRadarr(auth).Execute()
			if err != nil {
				return err
			}

			for _, v := range list {
				ids = append(ids, int64(v.GetId()))
			}
		}

		for _, rs := range s.RootModule().Resources {
			if rs.Type != resourceType {
				continue
			}

			for _, id := range ids {
				if strconv.FormatInt(id, 10) == rs.Primary.ID {
					return fmt.Errorf("%w: %s %s still exists", errArrConnection, resourceType, rs.Primary.ID)
				}
			}
		}

		return nil
	}
}
