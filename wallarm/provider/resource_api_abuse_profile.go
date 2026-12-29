package wallarm

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/wallarm/wallarm-go"
)

// apiAbuseBotTypes are the profile's bot types, one optional block each, in
// the order the API returns them.
var apiAbuseBotTypes = []string{
	"account_takeover",
	"api_abuse",
	"resource_consumption",
	"scraping",
	"security_crawlers",
}

func resourceWallarmAPIAbuseProfile() *schema.Resource {
	clientID := *defaultClientIDWithValidationSchema
	clientID.ForceNew = true

	s := map[string]*schema.Schema{
		"client_id": &clientID,
		"profile_id": {
			Type:        schema.TypeInt,
			Computed:    true,
			Description: "ID of the profile.",
		},
		"name": {
			Type:         schema.TypeString,
			Required:     true,
			ValidateFunc: validation.StringLenBetween(1, 128),
			Description:  "Name of the profile.",
		},
		"description": {
			Type:         schema.TypeString,
			Optional:     true,
			Default:      "",
			ValidateFunc: validation.StringLenBetween(0, 255),
			Description:  "Description of the profile.",
		},
		"applications": {
			Type:     schema.TypeSet,
			Required: true,
			MinItems: 1,
			MaxItems: 300,
			Elem: &schema.Schema{
				Type: schema.TypeInt,
				ValidateFunc: func(val any, key string) (warns []string, errs []error) {
					if v := val.(int); v != -1 && v <= 0 {
						errs = append(errs, fmt.Errorf("%q must be -1 (default application) or a positive application ID, got: %d", key, v))
					}
					return
				},
			},
			Description: "IDs of the applications the profile covers. An application belongs to at most one profile.",
		},
		"ignore_bad_ua_categories": {
			Type:     schema.TypeSet,
			Optional: true,
			Elem: &schema.Schema{
				Type:         schema.TypeString,
				ValidateFunc: validation.StringInSlice([]string{"scanner", "script", "crawler", "fake_good_bot"}, false),
			},
			Description: "Categories of bad User-Agent that the analysis does not count against a source.",
		},
		"enabled": {
			Type:        schema.TypeBool,
			Optional:    true,
			Default:     true,
			Description: "Whether the profile is enabled.",
		},
		"grouping_enabled": {
			Type:        schema.TypeBool,
			Optional:    true,
			Default:     false,
			Description: "Analyze behavior by: false analyzes requests to all domains of an application together (Applications), true analyzes each domain separately (Domains).",
		},
	}
	for _, bt := range apiAbuseBotTypes {
		s[bt] = apiAbuseBotTypeSchema()
	}

	return &schema.Resource{
		CreateContext: resourceWallarmAPIAbuseProfileCreate,
		ReadContext:   resourceWallarmAPIAbuseProfileRead,
		UpdateContext: resourceWallarmAPIAbuseProfileUpdate,
		DeleteContext: resourceWallarmAPIAbuseProfileDelete,
		Importer: &schema.ResourceImporter{
			StateContext: resourceWallarmAPIAbuseProfileImport,
		},
		Schema: s,
	}
}

func apiAbuseBotTypeSchema() *schema.Schema {
	return &schema.Schema{
		Type:         schema.TypeList,
		Optional:     true,
		MaxItems:     1,
		AtLeastOneOf: apiAbuseBotTypes,
		Description:  "Detection settings for this bot type. A bot type without a block is not detected.",
		Elem: &schema.Resource{
			Schema: map[string]*schema.Schema{
				"sensitivity": {
					Type:         schema.TypeString,
					Required:     true,
					ValidateFunc: validation.StringInSlice([]string{"paranoid", "normal", "safe"}, false),
					Description:  "Detection sensitivity: `paranoid`, `normal` or `safe`.",
				},
				"response_action": {
					Type:         schema.TypeString,
					Optional:     true,
					Default:      "black",
					ValidateFunc: validation.StringInSlice([]string{"black", "gray", "monitoring", "session", "ip_session"}, false),
					Description:  "Reaction to a detected bot.",
				},
				"block_time": {
					Type:         schema.TypeInt,
					Optional:     true,
					Default:      60,
					ValidateFunc: validation.IntBetween(1, 2147483647),
					Description:  "Minutes the source stays blocked.",
				},
			},
		},
	}
}

func expandAPIAbuseProfile(d *schema.ResourceData) *wallarm.APIAbuseProfileParams {
	params := &wallarm.APIAbuseProfileParams{
		Name:            d.Get("name").(string),
		Description:     d.Get("description").(string),
		Types:           []wallarm.APIAbuseBotTypeConfig{},
		Enabled:         d.Get("enabled").(bool),
		GroupingEnabled: d.Get("grouping_enabled").(bool),
	}
	for _, v := range d.Get("applications").(*schema.Set).List() {
		params.Applications = append(params.Applications, v.(int))
	}
	sort.Ints(params.Applications)
	for _, v := range d.Get("ignore_bad_ua_categories").(*schema.Set).List() {
		params.IgnoreBadUACategories = append(params.IgnoreBadUACategories, v.(string))
	}
	sort.Strings(params.IgnoreBadUACategories)
	for _, bt := range apiAbuseBotTypes {
		blocks := d.Get(bt).([]any)
		if len(blocks) == 0 || blocks[0] == nil {
			continue
		}
		b := blocks[0].(map[string]any)
		params.Types = append(params.Types, wallarm.APIAbuseBotTypeConfig{
			BotType:        bt,
			Sensitivity:    b["sensitivity"].(string),
			ResponseAction: b["response_action"].(string),
			BlockTime:      b["block_time"].(int),
		})
	}
	return params
}

func flattenAPIAbuseProfile(d *schema.ResourceData, clientID int, p *wallarm.APIAbuseProfile) error {
	values := map[string]any{
		"client_id":                clientID,
		"profile_id":               p.ID,
		"name":                     p.Name,
		"description":              p.Description,
		"applications":             p.Applications,
		"ignore_bad_ua_categories": p.IgnoreBadUACategories,
		"enabled":                  p.Enabled,
		"grouping_enabled":         p.GroupingEnabled,
	}
	for _, bt := range apiAbuseBotTypes {
		values[bt] = []any{}
	}
	for _, t := range p.Types {
		if _, ok := values[t.BotType]; !ok {
			log.Printf("[WARN] wallarm_api_abuse_profile %d: ignoring unknown bot type %q", p.ID, t.BotType)
			continue
		}
		values[t.BotType] = []any{map[string]any{
			"sensitivity":     t.Sensitivity,
			"response_action": t.ResponseAction,
			"block_time":      t.BlockTime,
		}}
	}
	for k, v := range values {
		if err := d.Set(k, v); err != nil {
			return fmt.Errorf("error setting %s: %w", k, err)
		}
	}
	return nil
}

// retryAPIAbuseConflict runs write until it succeeds, fails with an error
// other than 409, or APIAbuseConflictRetryTimeout passes. A 409 means an
// application is still in another profile, which a parallel update in the
// same apply may be about to release.
func retryAPIAbuseConflict(ctx context.Context, write func() error) error {
	return retry.RetryContext(ctx, APIAbuseConflictRetryTimeout, func() *retry.RetryError {
		err := write()
		var apiErr *wallarm.APIError
		if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusConflict {
			return retry.RetryableError(err)
		}
		if err != nil {
			return retry.NonRetryableError(err)
		}
		return nil
	})
}

func resourceWallarmAPIAbuseProfileCreate(ctx context.Context, d *schema.ResourceData, m any) diag.Diagnostics {
	client := apiClient(m)
	clientID, err := retrieveClientID(d, m)
	if err != nil {
		return diag.FromErr(err)
	}
	params := expandAPIAbuseProfile(d)

	var profile *wallarm.APIAbuseProfile
	if err := retryAPIAbuseConflict(ctx, func() error {
		var err error
		profile, err = client.APIAbuseProfileCreate(clientID, params)
		return err
	}); err != nil {
		return diag.FromErr(err)
	}

	d.SetId(fmt.Sprintf("%d/%d", clientID, profile.ID))
	if err := flattenAPIAbuseProfile(d, clientID, profile); err != nil {
		return diag.FromErr(err)
	}
	return nil
}

func resourceWallarmAPIAbuseProfileRead(_ context.Context, d *schema.ResourceData, m any) diag.Diagnostics {
	client := apiClient(m)
	clientID, profileID, err := parseAPIAbuseProfileID(d.Id())
	if err != nil {
		return diag.FromErr(err)
	}

	profile, err := client.APIAbuseProfileRead(clientID, profileID)
	if errors.Is(err, wallarm.ErrAPIAbuseProfileNotFound) {
		log.Printf("[WARN] wallarm_api_abuse_profile %s not found, removing from state", d.Id())
		d.SetId("")
		return nil
	}
	if err != nil {
		return diag.FromErr(err)
	}
	if err := flattenAPIAbuseProfile(d, clientID, profile); err != nil {
		return diag.FromErr(err)
	}
	return nil
}

func resourceWallarmAPIAbuseProfileUpdate(ctx context.Context, d *schema.ResourceData, m any) diag.Diagnostics {
	client := apiClient(m)
	clientID, profileID, err := parseAPIAbuseProfileID(d.Id())
	if err != nil {
		return diag.FromErr(err)
	}
	params := expandAPIAbuseProfile(d)

	if err := retryAPIAbuseConflict(ctx, func() error {
		return client.APIAbuseProfileUpdate(clientID, profileID, params)
	}); err != nil {
		return diag.FromErr(err)
	}

	// The API accepts an update of a deleted profile, so read it back.
	if diags := resourceWallarmAPIAbuseProfileRead(ctx, d, m); diags.HasError() {
		return diags
	}
	if d.Id() == "" {
		return diag.Errorf("wallarm_api_abuse_profile %d/%d was deleted outside Terraform", clientID, profileID)
	}
	return nil
}

func resourceWallarmAPIAbuseProfileDelete(_ context.Context, d *schema.ResourceData, m any) diag.Diagnostics {
	client := apiClient(m)
	clientID, profileID, err := parseAPIAbuseProfileID(d.Id())
	if err != nil {
		return diag.FromErr(err)
	}
	if err := client.APIAbuseProfileDelete(clientID, profileID); err != nil {
		return diag.FromErr(err)
	}
	return nil
}

func resourceWallarmAPIAbuseProfileImport(ctx context.Context, d *schema.ResourceData, m any) ([]*schema.ResourceData, error) {
	id := d.Id()
	if _, _, err := parseAPIAbuseProfileID(id); err != nil {
		return nil, err
	}
	if diags := resourceWallarmAPIAbuseProfileRead(ctx, d, m); diags.HasError() {
		return nil, fmt.Errorf("%s", diags[0].Summary)
	}
	if d.Id() == "" {
		return nil, fmt.Errorf("wallarm_api_abuse_profile: no profile with ID %q", id)
	}
	return []*schema.ResourceData{d}, nil
}

// parseAPIAbuseProfileID splits a "{client_id}/{profile_id}" resource ID.
func parseAPIAbuseProfileID(id string) (clientID, profileID int, err error) {
	parts := strings.Split(id, "/")
	if len(parts) == 2 {
		clientID, err = strconv.Atoi(parts[0])
		if err == nil {
			profileID, err = strconv.Atoi(parts[1])
		}
		if err == nil && clientID > 0 && profileID > 0 {
			return clientID, profileID, nil
		}
	}
	return 0, 0, fmt.Errorf("invalid id %q, should be in format \"{client_id}/{profile_id}\"", id)
}
