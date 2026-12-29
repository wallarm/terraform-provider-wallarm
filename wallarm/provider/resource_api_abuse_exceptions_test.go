package wallarm

import (
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
)

func TestAccWallarmAPIAbuseExceptions_Subnet(t *testing.T) {
	rnd := generateRandomResourceName(10)
	name := "wallarm_api_abuse_exceptions." + rnd
	appID := generateRandomNumber(100000)
	expiry := time.Now().Add(24 * time.Hour).UTC().Truncate(time.Second)
	net := fmt.Sprintf("10.%d.%d", acctest.RandIntRange(0, 256), acctest.RandIntRange(0, 256))

	config := func(ips ...string) string {
		quoted := ""
		for _, ip := range ips {
			quoted += strconv.Quote(ip) + ", "
		}
		return fmt.Sprintf(`
resource "wallarm_application" %[1]q {
  name   = "tf-test-%[1]s"
  app_id = %[2]s
}

resource "wallarm_api_abuse_exceptions" %[1]q {
  ip_range    = [%[3]s]
  application = [wallarm_application.%[1]s.app_id]
  reason      = "tf-test-%[1]s"
  time_format = "RFC3339"
  time        = %[4]q
}

data "wallarm_ip_lists" %[1]q {
  list_type  = "api_abuse_exceptions"
  depends_on = [wallarm_api_abuse_exceptions.%[1]s]
}
`, rnd, appID, quoted, expiry.Format(time.RFC3339))
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config(net+".1", net+".2"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "reason", "tf-test-"+rnd),
					resource.TestCheckResourceAttr(name, "entry_count", "2"),
					resource.TestCheckResourceAttr(name, "untracked_count", "0"),
					resource.TestCheckTypeSetElemNestedAttrs("data.wallarm_ip_lists."+rnd, "entries.*", map[string]string{
						"reason":    "tf-test-" + rnd,
						"values.0":  net + ".1/32",
						"rule_type": "subnet",
					}),
				),
			},
			// Import before the update: an ip_range-only update keeps the ID from
			// create, while import derives it from the current values.
			{
				ResourceName:      name,
				ImportState:       true,
				ImportStateVerify: true,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					rs, ok := s.RootModule().Resources[name]
					if !ok {
						return "", fmt.Errorf("%s not found in state", name)
					}
					return fmt.Sprintf("%s/subnet/%d/apps/%s", rs.Primary.Attributes["client_id"], expiry.Unix(), appID), nil
				},
			},
			{
				Config: config(net+".1", net+".3"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "ip_range.1", net+".3"),
					resource.TestCheckResourceAttr(name, "entry_count", "2"),
					resource.TestCheckResourceAttr(name, "untracked_count", "0"),
				),
			},
		},
	})
}
