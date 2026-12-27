package wallarm

import (
	"encoding/json"
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	wallarm "github.com/wallarm/wallarm-go"

	"github.com/wallarm/terraform-provider-wallarm/wallarm/common/resourcerule"
)

func TestAccRuleBolaExact(t *testing.T) {
	const config = `
resource "wallarm_rule_bola" "wallarm_rule_bola_exact" {
  mode = "block"

  action {
    type = "iequal"
    value = "bola_exact.example.com"
    point = {
      header = "HOST"
    }
  }

  reaction {
    block_by_session = 3000
    block_by_ip = 4000
  }

  threshold {
    count = 5
    period = 30
  }

  enumerated_parameters {
    mode = "exact"
    points {
      point     = ["header", "REFERER"]
      sensitive = false
    }
    points {
      point     = ["get", "id"]
      sensitive = true
    }
  }
}
`
	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckWallarmRuleBolaDestroy,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("wallarm_rule_bola.wallarm_rule_bola_exact", "mode", "block"),
					resource.TestCheckResourceAttr("wallarm_rule_bola.wallarm_rule_bola_exact", "action.#", "1"),
					resource.TestCheckResourceAttr("wallarm_rule_bola.wallarm_rule_bola_exact", "enumerated_parameters.0.mode", "exact"),
					resource.TestCheckResourceAttr("wallarm_rule_bola.wallarm_rule_bola_exact", "enumerated_parameters.0.points.0.sensitive", "false"),
				),
			},
			{
				ResourceName:            "wallarm_rule_bola.wallarm_rule_bola_exact",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"rule_type"},
			},
		},
	})
}

func TestAccRuleBolaRegexp(t *testing.T) {
	const config = `
resource "wallarm_rule_bola" "wallarm_rule_bola_regexp" {
  mode = "block"

  action {
    type = "iequal"
    value = "bola_regexp.example.com"
    point = {
      header = "HOST"
    }
  }

  reaction {
    block_by_session = 3000
    block_by_ip = 4000
  }

  threshold {
    count = 5
    period = 30
  }

  enumerated_parameters {
    mode                  = "regexp"
    name_regexps          = ["foo", "bar"]
    value_regexps         = ["baz"]
    additional_parameters = false
    plain_parameters      = false
  }
}
`
	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckWallarmRuleBolaDestroy,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("wallarm_rule_bola.wallarm_rule_bola_regexp", "mode", "block"),
					resource.TestCheckResourceAttr("wallarm_rule_bola.wallarm_rule_bola_regexp", "action.#", "1"),
				),
			},
			{
				ResourceName:            "wallarm_rule_bola.wallarm_rule_bola_regexp",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"rule_type"},
			},
		},
	})
}

func TestAccRuleBolaWithAdvancedConditions(t *testing.T) {
	const config = `
resource "wallarm_rule_bola" "wallarm_rule_bola_advanced_conditions" {
  mode = "block"

  action {
    type = "iequal"
    value = "bola_advanced.example.com"
    point = {
      header = "HOST"
    }
  }

  reaction {
    block_by_session = 3000
    block_by_ip = 4000
  }

  threshold {
    count = 5
    period = 30
  }

  enumerated_parameters {
    mode                  = "regexp"
    name_regexps          = ["foo", "bar"]
    value_regexps         = ["baz"]
    additional_parameters = false
    plain_parameters      = false
  }

  advanced_conditions {
    field    = "status_code"
    value    = ["400"]
    operator = "eq"
  }

}
`
	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckWallarmRuleBolaDestroy,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("wallarm_rule_bola.wallarm_rule_bola_advanced_conditions", "mode", "block"),
					resource.TestCheckResourceAttr("wallarm_rule_bola.wallarm_rule_bola_advanced_conditions", "action.#", "1"),
				),
			},
		},
	})
}

func TestAccRuleBolaWithArbitraryConditions(t *testing.T) {
	const config = `
resource "wallarm_rule_bola" "wallarm_rule_bola_arbitrary_conditions" {
  mode = "block"

  action {
    type = "iequal"
    value = "bola_arbitrary.example.com"
    point = {
      header = "HOST"
    }
  }

  reaction {
    block_by_session = 3000
    block_by_ip = 4000

  }

  threshold {
    count = 5
    period = 30
  }

  enumerated_parameters {
    mode                  = "regexp"
    name_regexps          = ["foo", "bar"]
    value_regexps         = ["baz"]
    additional_parameters = false
    plain_parameters      = false
  }

  arbitrary_conditions {
    point = [["header", "X-LOGIN"]]
    value    = ["value"]
    operator = "ne"
  }

}
`
	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckWallarmRuleBolaDestroy,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("wallarm_rule_bola.wallarm_rule_bola_arbitrary_conditions", "mode", "block"),
					resource.TestCheckResourceAttr("wallarm_rule_bola.wallarm_rule_bola_arbitrary_conditions", "action.#", "1"),
				),
			},
		},
	})
}

func testAccRuleBolaUpdateConfig(count int) string {
	return fmt.Sprintf(`
resource "wallarm_rule_bola" "update_count" {
  mode = "block"

  action {
    type = "iequal"
    value = "bola_update.example.com"
    point = {
      header = "HOST"
    }
  }

  reaction {
    block_by_session = 3000
    block_by_ip = 4000
  }

  threshold {
    count = %[1]d
    period = 30
  }

  enumerated_parameters {
    mode                  = "regexp"
    name_regexps          = ["foo", "bar"]
    value_regexps         = ["baz"]
    additional_parameters = false
    plain_parameters      = false
  }
}
`, count)
}

func TestAccRuleBolaUpdateInPlaceThresholdCount(t *testing.T) {
	resourceName := "wallarm_rule_bola.update_count"
	var firstRuleID string

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckWallarmRuleBolaDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccRuleBolaUpdateConfig(5),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "threshold.0.count", "5"),
					func(s *terraform.State) error {
						firstRuleID = s.RootModule().Resources[resourceName].Primary.Attributes["rule_id"]
						return nil
					},
				),
			},
			{
				Config: testAccRuleBolaUpdateConfig(10),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "threshold.0.count", "10"),
					func(s *terraform.State) error {
						newID := s.RootModule().Resources[resourceName].Primary.Attributes["rule_id"]
						if newID != firstRuleID {
							return fmt.Errorf("expected rule_id to stay stable on in-place update, was %s now %s", firstRuleID, newID)
						}
						return nil
					},
				),
			},
		},
	})
}

func testAccCheckWallarmRuleBolaDestroy(s *terraform.State) error {
	return testAccCheckHintDestroyed(s, "wallarm_rule_bola")
}

// TestAccRuleBola_ExactRejectsNameRegexps verifies plan-time rejection of
// `name_regexps` populated alongside `mode = "exact"`. Mapper would silently
// drop the field on PUT — perpetual diff. PlanOnly + ExpectError, no API contact.
func TestAccRuleBola_ExactRejectsNameRegexps(t *testing.T) {
	rnd := generateRandomResourceName(5)
	config := fmt.Sprintf(`
resource "wallarm_rule_bola" %[1]q {
  mode = "block"
  action {
    type  = "iequal"
    value = "bola_exact_reject.example.com"
    point = { header = "HOST" }
  }
  reaction { block_by_ip = 600 }
  threshold {
    count  = 5
    period = 30
  }
  enumerated_parameters {
    mode         = "exact"
    name_regexps = ["foo"]
    points {
      point     = ["header", "REFERER"]
      sensitive = true
    }
  }
}`, rnd)
	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      config,
				PlanOnly:    true,
				ExpectError: regexp.MustCompile(`name_regexps.*not allowed when mode = "exact"`),
			},
		},
	})
}

// The API returns integer point indexes (`["path", 0]`); Read must store them
// in the string-typed `point` list instead of dropping the whole block.
func TestRuleBolaEnumeratedParametersNumericPointSetsState(t *testing.T) {
	var ep wallarm.EnumeratedParameters
	if err := json.Unmarshal([]byte(`{"mode":"exact","points":[{"sensitive":false,"point":["path",0]}]}`), &ep); err != nil {
		t.Fatalf("decode: %v", err)
	}
	d := schema.TestResourceDataRaw(t, resourceWallarmBola().Schema, map[string]any{})
	if err := d.Set("enumerated_parameters", resourcerule.EnumeratedParametersToTF(&ep)); err != nil {
		t.Fatalf("set enumerated_parameters: %v", err)
	}
	if got := d.Get("enumerated_parameters.0.points.0.point.1"); got != "0" {
		t.Errorf("point index: got %#v, want \"0\"", got)
	}
}

func TestAccRuleBolaExactNumericPoint(t *testing.T) {
	const config = `
resource "wallarm_rule_bola" "wallarm_rule_bola_numeric_point" {
  mode = "block"

  action {
    type = "iequal"
    value = "bola_numeric_point.example.com"
    point = {
      header = "HOST"
    }
  }

  reaction {
    block_by_ip = 1800
  }

  threshold {
    count = 45
    period = 60
  }

  enumerated_parameters {
    mode = "exact"
    points {
      point     = ["path", "0"]
      sensitive = false
    }
  }
}
`
	const name = "wallarm_rule_bola.wallarm_rule_bola_numeric_point"
	resource.ParallelTest(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV5ProviderFactories: testAccProtoV5ProviderFactories,
		CheckDestroy:             testAccCheckWallarmRuleBolaDestroy,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(name, "enumerated_parameters.0.mode", "exact"),
					resource.TestCheckResourceAttr(name, "enumerated_parameters.0.points.#", "1"),
					resource.TestCheckResourceAttr(name, "enumerated_parameters.0.points.0.point.0", "path"),
					resource.TestCheckResourceAttr(name, "enumerated_parameters.0.points.0.point.1", "0"),
				),
			},
			{
				ResourceName:            name,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"rule_type"},
			},
		},
	})
}
