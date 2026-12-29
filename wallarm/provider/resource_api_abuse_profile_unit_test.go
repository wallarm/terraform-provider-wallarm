package wallarm

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"sort"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/wallarm/wallarm-go"
)

func TestResourceWallarmAPIAbuseProfile_Schema(t *testing.T) {
	if err := resourceWallarmAPIAbuseProfile().InternalValidate(nil, true); err != nil {
		t.Fatal(err)
	}
}

func TestExpandAPIAbuseProfile(t *testing.T) {
	d := schema.TestResourceDataRaw(t, resourceWallarmAPIAbuseProfile().Schema, map[string]any{
		"name":                     "bots",
		"applications":             []any{7, -1},
		"ignore_bad_ua_categories": []any{"script", "crawler"},
		"scraping":                 []any{map[string]any{"sensitivity": "normal"}},
		"api_abuse":                []any{map[string]any{"sensitivity": "safe", "response_action": "monitoring", "block_time": 5}},
	})

	want := &wallarm.APIAbuseProfileParams{
		Name:         "bots",
		Description:  "",
		Applications: []int{-1, 7},
		Types: []wallarm.APIAbuseBotTypeConfig{
			{BotType: "api_abuse", Sensitivity: "safe", ResponseAction: "monitoring", BlockTime: 5},
			{BotType: "scraping", Sensitivity: "normal", ResponseAction: "black", BlockTime: 60},
		},
		IgnoreBadUACategories: []string{"crawler", "script"},
		Enabled:               true,
		GroupingEnabled:       false,
	}
	if got := expandAPIAbuseProfile(d); !reflect.DeepEqual(got, want) {
		t.Errorf("expandAPIAbuseProfile() = %+v, want %+v", got, want)
	}
}

func TestFlattenAPIAbuseProfile(t *testing.T) {
	d := schema.TestResourceDataRaw(t, resourceWallarmAPIAbuseProfile().Schema, map[string]any{})
	err := flattenAPIAbuseProfile(d, 8649, &wallarm.APIAbuseProfile{
		ID:           56740,
		Name:         "bots",
		Description:  "d",
		Applications: []int{-1, 7},
		Types: []wallarm.APIAbuseBotTypeConfig{
			{BotType: "account_takeover", Sensitivity: "paranoid", ResponseAction: "gray", BlockTime: 120},
			{BotType: "future_bot", Sensitivity: "normal", ResponseAction: "black", BlockTime: 60},
		},
		IgnoreBadUACategories: []string{"scanner"},
		Enabled:               false,
		GroupingEnabled:       true,
	})
	if err != nil {
		t.Fatal(err)
	}

	if got := d.Get("profile_id"); got != 56740 {
		t.Errorf("profile_id = %v, want 56740", got)
	}
	if got := d.Get("client_id"); got != 8649 {
		t.Errorf("client_id = %v, want 8649", got)
	}
	apps := []int{}
	for _, v := range d.Get("applications").(*schema.Set).List() {
		apps = append(apps, v.(int))
	}
	sort.Ints(apps)
	if !reflect.DeepEqual(apps, []int{-1, 7}) {
		t.Errorf("applications = %v, want [-1 7]", apps)
	}
	if got := d.Get("ignore_bad_ua_categories").(*schema.Set).List(); !reflect.DeepEqual(got, []any{"scanner"}) {
		t.Errorf("ignore_bad_ua_categories = %v, want [scanner]", got)
	}
	wantATO := []any{map[string]any{"sensitivity": "paranoid", "response_action": "gray", "block_time": 120}}
	if got := d.Get("account_takeover"); !reflect.DeepEqual(got, wantATO) {
		t.Errorf("account_takeover = %v, want %v", got, wantATO)
	}
	for _, bt := range []string{"api_abuse", "resource_consumption", "scraping", "security_crawlers"} {
		if got := d.Get(bt).([]any); len(got) != 0 {
			t.Errorf("%s = %v, want empty", bt, got)
		}
	}
	if d.Get("enabled").(bool) || !d.Get("grouping_enabled").(bool) {
		t.Errorf("enabled = %v, grouping_enabled = %v, want false, true", d.Get("enabled"), d.Get("grouping_enabled"))
	}
}

func TestParseAPIAbuseProfileID(t *testing.T) {
	c, p, err := parseAPIAbuseProfileID("8649/56740")
	if err != nil || c != 8649 || p != 56740 {
		t.Errorf(`parseAPIAbuseProfileID("8649/56740") = %d, %d, %v`, c, p, err)
	}
	for _, id := range []string{"", "8649", "8649/", "/56740", "8649/x", "8649/56740/1", "0/56740", "8649/-1"} {
		if _, _, err := parseAPIAbuseProfileID(id); err == nil {
			t.Errorf("parseAPIAbuseProfileID(%q): want an error", id)
		}
	}
}

func TestRetryAPIAbuseConflict(t *testing.T) {
	conflict := wallarm.NewAPIError(http.StatusConflict, `{"status":409}`)
	calls := 0
	err := retryAPIAbuseConflict(context.Background(), func() error {
		calls++
		if calls < 3 {
			return conflict
		}
		return nil
	})
	if err != nil || calls != 3 {
		t.Errorf("after two conflicts: err = %v, calls = %d, want nil, 3", err, calls)
	}

	calls = 0
	err = retryAPIAbuseConflict(context.Background(), func() error {
		calls++
		return wallarm.NewAPIError(http.StatusUnprocessableEntity, `{"status":422}`)
	})
	var apiErr *wallarm.APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusUnprocessableEntity || calls != 1 {
		t.Errorf("on 422: err = %v, calls = %d, want the 422 after one call", err, calls)
	}
}
