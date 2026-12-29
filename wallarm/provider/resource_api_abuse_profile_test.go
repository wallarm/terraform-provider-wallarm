package wallarm

import (
	"errors"
	"fmt"
	"strconv"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/wallarm/wallarm-go"
)

func TestAccWallarmAPIAbuseProfile_Basic(t *testing.T) {
	rnd := generateRandomResourceName(5)
	name := "wallarm_api_abuse_profile." + rnd
	appX, _ := strconv.Atoi(generateRandomNumber(100000))
	appY := appX + 1

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckWallarmAPIAbuseProfileDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccWallarmAPIAbuseProfileApps(rnd, appX, appY) + fmt.Sprintf(`
resource "wallarm_api_abuse_profile" %[1]q {
  name         = "tf-test-%[1]s"
  applications = [wallarm_application.%[1]s_0.app_id]

  api_abuse {
    sensitivity = "normal"
  }
}
`, rnd),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(name, "profile_id"),
					resource.TestCheckResourceAttr(name, "name", "tf-test-"+rnd),
					resource.TestCheckResourceAttr(name, "description", ""),
					resource.TestCheckResourceAttr(name, "applications.#", "1"),
					resource.TestCheckTypeSetElemAttr(name, "applications.*", strconv.Itoa(appX)),
					resource.TestCheckResourceAttr(name, "api_abuse.0.sensitivity", "normal"),
					resource.TestCheckResourceAttr(name, "api_abuse.0.response_action", "black"),
					resource.TestCheckResourceAttr(name, "api_abuse.0.block_time", "60"),
					resource.TestCheckResourceAttr(name, "scraping.#", "0"),
					resource.TestCheckResourceAttr(name, "enabled", "true"),
					resource.TestCheckResourceAttr(name, "grouping_enabled", "false"),
				),
			},
			{
				Config: testAccWallarmAPIAbuseProfileApps(rnd, appX, appY) + fmt.Sprintf(`
resource "wallarm_api_abuse_profile" %[1]q {
  name                     = "tf-test-%[1]s-2"
  description              = "managed by Terraform"
  applications             = [wallarm_application.%[1]s_1.app_id, wallarm_application.%[1]s_0.app_id]
  ignore_bad_ua_categories = ["script", "crawler"]
  enabled                  = false
  grouping_enabled         = true

  api_abuse {
    sensitivity     = "safe"
    response_action = "monitoring"
  }

  scraping {
    sensitivity     = "paranoid"
    response_action = "gray"
    block_time      = 120
  }
}
`, rnd),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "name", "tf-test-"+rnd+"-2"),
					resource.TestCheckResourceAttr(name, "description", "managed by Terraform"),
					resource.TestCheckResourceAttr(name, "applications.#", "2"),
					resource.TestCheckResourceAttr(name, "ignore_bad_ua_categories.#", "2"),
					resource.TestCheckResourceAttr(name, "api_abuse.0.sensitivity", "safe"),
					resource.TestCheckResourceAttr(name, "api_abuse.0.response_action", "monitoring"),
					resource.TestCheckResourceAttr(name, "scraping.0.block_time", "120"),
					resource.TestCheckResourceAttr(name, "enabled", "false"),
					resource.TestCheckResourceAttr(name, "grouping_enabled", "true"),
				),
			},
			{
				ResourceName:      name,
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

// TestAccWallarmAPIAbuseProfile_MoveApplication moves an application from one
// profile to another in a single apply: the two updates run in parallel, so
// the receiving profile can hit a 409 and retry until the other releases it.
func TestAccWallarmAPIAbuseProfile_MoveApplication(t *testing.T) {
	rnd := generateRandomResourceName(5)
	appX, _ := strconv.Atoi(generateRandomNumber(100000))
	appY := appX + 1
	appZ := appX + 2

	config := func(aApps, bApps string) string {
		return testAccWallarmAPIAbuseProfileApps(rnd, appX, appY, appZ) + fmt.Sprintf(`
resource "wallarm_api_abuse_profile" "%[1]s_a" {
  name         = "tf-test-%[1]s-a"
  applications = [%[2]s]

  account_takeover {
    sensitivity = "normal"
  }
}

resource "wallarm_api_abuse_profile" "%[1]s_b" {
  name         = "tf-test-%[1]s-b"
  applications = [%[3]s]

  account_takeover {
    sensitivity = "normal"
  }
}
`, rnd, aApps, bApps)
	}
	app := func(i int) string { return fmt.Sprintf("wallarm_application.%s_%d.app_id", rnd, i) }

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckWallarmAPIAbuseProfileDestroy,
		Steps: []resource.TestStep{
			{
				Config: config(app(0)+", "+app(1), app(2)),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("wallarm_api_abuse_profile."+rnd+"_a", "applications.#", "2"),
					resource.TestCheckResourceAttr("wallarm_api_abuse_profile."+rnd+"_b", "applications.#", "1"),
				),
			},
			{
				Config: config(app(1), app(0)+", "+app(2)),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("wallarm_api_abuse_profile."+rnd+"_a", "applications.#", "1"),
					resource.TestCheckTypeSetElemAttr("wallarm_api_abuse_profile."+rnd+"_a", "applications.*", strconv.Itoa(appY)),
					resource.TestCheckResourceAttr("wallarm_api_abuse_profile."+rnd+"_b", "applications.#", "2"),
					resource.TestCheckTypeSetElemAttr("wallarm_api_abuse_profile."+rnd+"_b", "applications.*", strconv.Itoa(appX)),
				),
			},
		},
	})
}

// testAccWallarmAPIAbuseProfileApps declares one application per ID, named
// "<rnd>_<index>".
func testAccWallarmAPIAbuseProfileApps(rnd string, ids ...int) string {
	out := ""
	for i, id := range ids {
		out += fmt.Sprintf(`
resource "wallarm_application" "%[1]s_%[2]d" {
  name   = "tf-test-%[1]s-%[2]d"
  app_id = %[3]d
}
`, rnd, i, id)
	}
	return out
}

func testAccCheckWallarmAPIAbuseProfileDestroy(s *terraform.State) error {
	api, err := testAccNewAPIClient()
	if err != nil {
		return err
	}
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "wallarm_api_abuse_profile" {
			continue
		}
		clientID, profileID, err := parseAPIAbuseProfileID(rs.Primary.ID)
		if err != nil {
			return err
		}
		_, err = api.APIAbuseProfileRead(clientID, profileID)
		if err == nil {
			return fmt.Errorf("wallarm_api_abuse_profile %s still exists", rs.Primary.ID)
		}
		if !errors.Is(err, wallarm.ErrAPIAbuseProfileNotFound) {
			return err
		}
	}
	return nil
}
