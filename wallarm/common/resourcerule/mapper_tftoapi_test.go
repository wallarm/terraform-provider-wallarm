package resourcerule

import (
	"encoding/json"
	"reflect"
	"testing"

	wallarm "github.com/wallarm/wallarm-go"
)

func TestEnumeratedParametersToAPI_RegexpModeAbsentBoolsYieldNilPointer(t *testing.T) {
	// Documents the mapper contract: keys absent from the block map produce
	// nil pointers on the API struct (not &false). The SDK fills these
	// keys with `false` from the type zero when the user omits them in
	// HCL, so under normal Create/Update the keys ARE present and the
	// mapper sends `&false`. This test asserts the contract for callers
	// that build the map directly (unit tests, future helpers).
	input := []any{
		map[string]any{
			"mode":          "regexp",
			"name_regexps":  []any{"foo"},
			"value_regexps": []any{"bar"},
		},
	}
	got, err := EnumeratedParametersToAPI(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.PlainParameters != nil {
		t.Errorf("expected nil PlainParameters, got %v", *got.PlainParameters)
	}
	if got.AdditionalParameters != nil {
		t.Errorf("expected nil AdditionalParameters, got %v", *got.AdditionalParameters)
	}
}

func TestThresholdToAPI_Empty(t *testing.T) {
	got, err := ThresholdToAPI([]any{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != nil {
		t.Errorf("expected nil, got %v", got)
	}
}

func TestThresholdToAPI_Values(t *testing.T) {
	input := []any{
		map[string]any{"count": 10, "period": 60},
	}
	got, err := ThresholdToAPI(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Count != 10 || got.Period != 60 {
		t.Errorf("expected count=10 period=60, got count=%d period=%d", got.Count, got.Period)
	}
}

func TestReactionToAPI_Empty(t *testing.T) {
	got, err := ReactionToAPI([]any{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != nil {
		t.Errorf("expected nil, got %v", got)
	}
}

func TestReactionToAPI_Values(t *testing.T) {
	input := []any{
		map[string]any{"block_by_session": 600, "block_by_ip": 0, "graylist_by_ip": 0},
	}
	got, err := ReactionToAPI(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.BlockBySession == nil || *got.BlockBySession != 600 {
		t.Errorf("expected block_by_session=600, got %v", got.BlockBySession)
	}
	if got.BlockByIP != nil {
		t.Errorf("expected block_by_ip=nil (zero value), got %v", got.BlockByIP)
	}
}

func TestEnumeratedParametersToAPI_Empty(t *testing.T) {
	got, err := EnumeratedParametersToAPI([]any{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != nil {
		t.Errorf("expected nil, got %v", got)
	}
}

func TestAdvancedConditionsToAPI_Empty(t *testing.T) {
	got, err := AdvancedConditionsToAPI([]any{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != nil {
		t.Errorf("expected nil, got %v", got)
	}
}

func TestAdvancedConditionsToAPI_Values(t *testing.T) {
	input := []any{
		map[string]any{
			"field":    "ip",
			"operator": "eq",
			"value":    []any{"1.2.3.4"},
		},
	}
	got, err := AdvancedConditionsToAPI(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("expected 1, got %d", len(got))
	}
	if got[0].Field != "ip" || got[0].Operator != "eq" {
		t.Errorf("wrong fields: %+v", got[0])
	}
	if len(got[0].Value) != 1 || got[0].Value[0] != "1.2.3.4" {
		t.Errorf("wrong value: %v", got[0].Value)
	}
}

func TestEnumeratedParametersToAPI_RegexpMode(t *testing.T) {
	input := []any{
		map[string]any{
			"mode":                  "regexp",
			"name_regexps":          []any{"^user_"},
			"value_regexps":         []any{"\\d+"},
			"plain_parameters":      true,
			"additional_parameters": false,
		},
	}
	got, err := EnumeratedParametersToAPI(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Mode != "regexp" {
		t.Errorf("mode: got %q, want regexp", got.Mode)
	}
	if len(got.NameRegexps) != 1 || got.NameRegexps[0] != "^user_" {
		t.Errorf("name_regexps: got %v", got.NameRegexps)
	}
	if got.PlainParameters == nil || !*got.PlainParameters {
		t.Errorf("plain_parameters: got %v", got.PlainParameters)
	}
	if got.AdditionalParameters == nil || *got.AdditionalParameters {
		t.Errorf("additional_parameters: got %v", got.AdditionalParameters)
	}
}

func TestEnumeratedParametersToAPI_RegexpModePassesThroughLists(t *testing.T) {
	// v2.3.8: the mapper no longer substitutes [""] for empty lists.
	// EnumeratedParamsCustomizeDiff guarantees both lists are non-empty in
	// regexp mode at plan time; the mapper just passes them through.
	input := []any{
		map[string]any{
			"mode":          "regexp",
			"name_regexps":  []any{""},
			"value_regexps": []any{"foo"},
		},
	}
	got, err := EnumeratedParametersToAPI(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got.NameRegexps) != 1 || got.NameRegexps[0] != "" {
		t.Errorf("expected NameRegexps=[\"\"], got %v", got.NameRegexps)
	}
	if len(got.ValueRegexp) != 1 || got.ValueRegexp[0] != "foo" {
		t.Errorf("expected ValueRegexp=[\"foo\"], got %v", got.ValueRegexp)
	}
}

// TestEnumeratedParametersToAPI_RegexpListsPreserveNils reproduces the v2.3.8
// production drift: SDKv2 normalizes the empty-string element in a TypeString
// list to cty.NullVal, which arrives at d.Get as a `nil` entry. The shared
// ConvertToStringSlice would skip the nil → empty slice → `omitempty` drops
// the field from the JSON → API rejects regexp-mode payload. convertRegexpList
// preserves nil → "" so the user's HCL `[""]` reaches the wire unchanged.
func TestEnumeratedParametersToAPI_RegexpListsPreserveNils(t *testing.T) {
	input := []any{
		map[string]any{
			"mode":          "regexp",
			"name_regexps":  []any{"foo", "bar"},
			"value_regexps": []any{nil}, // user wrote `[""]` in HCL
		},
	}
	got, err := EnumeratedParametersToAPI(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got.ValueRegexp) != 1 || got.ValueRegexp[0] != "" {
		t.Errorf("expected ValueRegexp=[\"\"], got %v", got.ValueRegexp)
	}
}

func TestEnumeratedParametersToAPI_ExactMode(t *testing.T) {
	input := []any{
		map[string]any{
			"mode": "exact",
			"points": []any{
				map[string]any{
					"point":     []any{"get", "password"},
					"sensitive": true,
				},
			},
		},
	}
	got, err := EnumeratedParametersToAPI(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Mode != "exact" {
		t.Errorf("mode: got %q, want exact", got.Mode)
	}
	if len(got.Points) != 1 {
		t.Fatalf("expected 1 points, got %d", len(got.Points))
	}
	if !got.Points[0].Sensitive {
		t.Errorf("expected sensitive=true, got false")
	}
}

func TestEnumeratedParametersToAPI_ExactModeEmptyPoints(t *testing.T) {
	input := []any{
		map[string]any{"mode": "exact", "points": []any{}},
	}
	got, err := EnumeratedParametersToAPI(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Mode != "exact" {
		t.Errorf("mode: got %q, want exact", got.Mode)
	}
	if got.Points != nil {
		t.Errorf("expected nil points for empty input, got %v", got.Points)
	}
}

func TestArbitraryConditionsToAPI_Empty(t *testing.T) {
	got, err := ArbitraryConditionsToAPI([]any{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != nil {
		t.Errorf("expected nil, got %v", got)
	}
}

func TestArbitraryConditionsToAPI_SingleCondition(t *testing.T) {
	input := []any{
		map[string]any{
			"point": []any{
				[]any{"header", "HOST"},
			},
			"operator": "eq",
			"value":    []any{"example.com"},
		},
	}
	got, err := ArbitraryConditionsToAPI(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("expected 1 condition, got %d", len(got))
	}
	if got[0].Operator != "eq" {
		t.Errorf("operator: got %q, want eq", got[0].Operator)
	}
	if len(got[0].Value) != 1 || got[0].Value[0] != "example.com" {
		t.Errorf("value: got %v", got[0].Value)
	}
	if len(got[0].Point) != 1 || len(got[0].Point[0]) != 2 {
		t.Errorf("point shape: got %v", got[0].Point)
	}
}

func exactInput(points ...[]any) []any {
	list := make([]any, 0, len(points))
	for _, p := range points {
		list = append(list, map[string]any{"point": p, "sensitive": false})
	}
	return []any{map[string]any{"mode": "exact", "points": list}}
}

func TestEnumeratedParametersToAPI_ExactModeIndexTypesSendIntegers(t *testing.T) {
	// references/point.md § 6.2: point types whose value is an integer index.
	indexTypes := []string{
		"path", "array", "json_array", "grpc",
		"xml_pi", "xml_dtd_entity", "xml_tag_array", "xml_comment",
		"viewstate_array", "viewstate_pair", "viewstate_triplet",
	}
	for _, typ := range indexTypes {
		t.Run(typ, func(t *testing.T) {
			got, err := EnumeratedParametersToAPI(exactInput([]any{typ, "7"}))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			want := []any{typ, 7}
			if !reflect.DeepEqual(got.Points[0].Point, want) {
				t.Errorf("point: got %#v, want %#v", got.Points[0].Point, want)
			}
		})
	}
}

func TestEnumeratedParametersToAPI_ExactModePointChains(t *testing.T) {
	cases := []struct {
		name  string
		point []any
		want  []any
	}{
		{"string key stays string", []any{"get", "123"}, []any{"get", "123"}},
		{"zero index", []any{"path", "0"}, []any{"path", 0}},
		{"multi-digit index", []any{"array", "10"}, []any{"array", 10}},
		{"non-index key keeps leading zero", []any{"get", "01"}, []any{"get", "01"}},
		{"header key stays string", []any{"header", "0"}, []any{"header", "0"}},
		{"json key stays string", []any{"post", "json_doc", "json", "1"}, []any{"post", "json_doc", "json", "1"}},
		{"index mid-chain", []any{"post", "json_doc", "array", "3", "hash", "id"}, []any{"post", "json_doc", "array", 3, "hash", "id"}},
		{"nested indexes", []any{"post", "json_doc", "json_array", "0", "json_array", "2"}, []any{"post", "json_doc", "json_array", 0, "json_array", 2}},
		{"key named like an index type", []any{"get", "path"}, []any{"get", "path"}},
		{"key named like an index type mid-chain", []any{"post", "json_doc", "hash", "array", "hash", "id"}, []any{"post", "json_doc", "hash", "array", "hash", "id"}},
		{"index type without a value", []any{"path"}, []any{"path"}},
		{"simple elements only", []any{"uri"}, []any{"uri"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := EnumeratedParametersToAPI(exactInput(tc.point))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(got.Points[0].Point, tc.want) {
				t.Errorf("point: got %#v, want %#v", got.Points[0].Point, tc.want)
			}
		})
	}
}

func TestEnumeratedParametersToAPI_ExactModeRejectsNonIntegerIndex(t *testing.T) {
	cases := map[string][]any{
		"word":      {"path", "abc"},
		"fraction":  {"array", "1.5"},
		"empty":     {"path", nil},
		"mid-chain": {"post", "json_doc", "json_array", "x", "hash", "id"},
		// Non-canonical integers would be sent as 1 / 0 and read back as
		// "1" / "0", leaving a permanent diff against the config.
		"leading zero":  {"path", "01"},
		"double zero":   {"path", "00"},
		"plus sign":     {"array", "+1"},
		"negative zero": {"json_array", "-0"},
	}
	for name, point := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := EnumeratedParametersToAPI(exactInput(point)); err == nil {
				t.Errorf("expected an error for point %#v", point)
			}
		})
	}
}

func TestEnumeratedParametersToAPI_ExactModeDoesNotMutateInput(t *testing.T) {
	point := []any{"path", "0"}
	if _, err := EnumeratedParametersToAPI(exactInput(point)); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if point[1] != "0" {
		t.Errorf("input mutated: got %#v", point)
	}
}

func TestEnumeratedParametersExactMode_RoundTrip(t *testing.T) {
	const payload = `{"mode":"exact","points":[{"point":["path",0],"sensitive":false},{"point":["post","json_doc","array",2,"hash","id"],"sensitive":true},{"point":["get","123"],"sensitive":false}]}`
	var ep wallarm.EnumeratedParameters
	if err := json.Unmarshal([]byte(payload), &ep); err != nil {
		t.Fatalf("decode: %v", err)
	}
	back, err := EnumeratedParametersToAPI(EnumeratedParametersToTF(&ep))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got, err := json.Marshal(back)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	if string(got) != payload {
		t.Errorf("round trip:\n got %s\nwant %s", got, payload)
	}
}
