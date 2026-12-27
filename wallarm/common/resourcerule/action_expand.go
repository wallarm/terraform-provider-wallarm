package resourcerule

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	wallarm "github.com/wallarm/wallarm-go"
)

// nolint
func ExpandSetToActionDetailsList(action *schema.Set) ([]wallarm.ActionDetails, error) {
	var as []wallarm.ActionDetails
	for _, actionMap := range action.List() {
		// Derive maps consecutively from a Set List
		actionMap := actionMap.(map[string]any)

		// Make keys of map sorted to
		// then iterate over a map in order
		keys := make([]string, 0, len(actionMap))
		for k := range actionMap {
			keys = append(keys, k)
		}
		sort.Strings(keys)

		a := wallarm.ActionDetails{}
		for _, k := range keys {
			switch k {
			case "point":
				point := actionMap[k].(map[string]any)
				for pointKey, pointValue := range point {
					switch pointKey {
					case Path:
						// Marshalling of the number leads to float64 even though it was int initially
						// Therefore, we parse string into float64 to compare structs properly afterwards
						pointValue, err := strconv.ParseFloat(pointValue.(string), 64)
						if err != nil {
							return nil, err
						}
						a.Point = []any{pointKey, pointValue}
					case "action_name", "action_ext", "method",
						"proto", "scheme", "uri":
						a.Point = []any{pointKey}
						// This is required by the API when case is insensitive
						switch actionMap["type"] {
						case Iequal:
							a.Value = strings.ToLower(pointValue.(string))
						case "absent":
							a.Value = nil
						default:
							a.Value = pointValue.(string)
						}
					case "instance":
						a.Point = []any{pointKey}
						a.Value = pointValue.(string)
						a.Type = "equal" // default; overridden by the "type" key if explicitly set
					case Header:
						// This is required by the API when a header field is specified
						a.Point = []any{pointKey, strings.ToUpper(pointValue.(string))}
					case "query":
						// This is required by the API when case is insensitive
						if actionMap["type"] == Iequal {
							a.Point = []any{"get", strings.ToLower(pointValue.(string))}
						} else {
							a.Point = []any{"get", pointValue.(string)}
						}
					default:
						// This is required by the API when case is insensitive
						if actionMap["type"] == "iequal" {
							a.Point = []any{pointKey, strings.ToLower(pointValue.(string))}
						} else {
							a.Point = []any{pointKey, pointValue.(string)}
						}
					}
				}

			case "type":
				// Fill out only when it is presented
				// Then default values will be omitted in the JSON request body
				// Otherwise, the API returns 4xx back due to the incorrect schema
				if actionMap[k].(string) != "" {
					a.Type = actionMap[k].(string)
				}
			case "value":
				if actionMap[k].(string) != "" {
					if actionMap["type"] == "iequal" {
						a.Value = strings.ToLower(actionMap[k].(string))
					} else {
						a.Value = actionMap[k].(string)
					}
				}
			}
		}

		// Check if there is anything to append, ensure it's not a default branch
		if a.Type != "" {
			as = append(as, a)
		}
	}
	// Check if this is for a default branch
	if len(as) == 0 {
		as = []wallarm.ActionDetails{}
	}
	return as, nil
}

// pairedPointTypes are the point elements that consume the next element as
// their key or index. Keep in sync with references/point.md (refreshed every
// 30 days from spec/point_map.json via scripts/fetch_point_refs.py).
var pairedPointTypes = map[string]bool{
	// Core
	"hash": true, "array": true, "json": true, "json_obj": true, "json_array": true,
	// HTTP
	pointKeyHeader: true, "cookie": true, pointKeyGet: true, "path": true, "multipart": true,
	"form_urlencoded": true, "content_disp": true, "response_header": true,
	// XML
	"xml_pi": true, "xml_dtd_entity": true, "xml_tag_array": true, "xml_tag": true,
	"xml_attr": true, "xml_comment": true,
	// JWT / Protobuf / gRPC
	"jwt": true, "grpc": true, "protobuf": true,
	// ViewState
	"viewstate_array": true, "viewstate_pair": true, "viewstate_triplet": true,
	"viewstate_dict": true, "viewstate_sparse_array": true,
	// GraphQL
	"gql_query": true, "gql_mutation": true, "gql_subscription": true, "gql_fragment": true,
	"gql_dir": true, "gql_spread": true, "gql_type": true, "gql_var": true,
}

// indexPointTypes are the paired point elements whose value is an integer
// index (references/point.md § 6.2); the API stores it as a JSON number.
var indexPointTypes = map[string]bool{
	"path": true, "array": true, "json_array": true, "grpc": true,
	"xml_pi": true, "xml_dtd_entity": true, "xml_tag_array": true, "xml_comment": true,
	"viewstate_array": true, "viewstate_pair": true, "viewstate_triplet": true,
}

// WrapPointElements converts a flat API point array into a 2D string slice
// for the Terraform point schema. 2-part elements (hash, header, get, form_urlencoded, etc.)
// consume the next element as their value; 1-part elements (post, json_doc, uri, etc.) stand alone.
func WrapPointElements(input []any) [][]string {
	var result [][]string
	for i := 0; i < len(input); i++ {
		element := fmt.Sprintf("%v", input[i])
		if typ, ok := input[i].(string); ok && pairedPointTypes[typ] && i+1 < len(input) {
			result = append(result, []string{element, fmt.Sprintf("%v", input[i+1])})
			i++
			continue
		}
		result = append(result, []string{element})
	}
	return result
}

// ExpandPointsToTwoDimensionalArray converts the Terraform point schema (list of lists of strings)
// to the API TwoDimensionalSlice format. Numeric-value point types (path, array, etc.) are
// converted from string to float64.
func ExpandPointsToTwoDimensionalArray(ps []any) (wallarm.TwoDimensionalSlice, error) {
	if len(ps) == 0 {
		return nil, nil
	}
	points := make(wallarm.TwoDimensionalSlice, len(ps))
	for i, point := range ps {
		pointSlice := point.([]any)
		switch pointSlice[0] {
		case "path", "array", "grpc", "json_array", "xml_comment",
			"xml_dtd_entity", "xml_pi", "xml_tag_array":
			// Align to the []string{} schema, float is used since marshalling considers numbers as float64
			if len(pointSlice) > 1 {
				number, err := strconv.ParseFloat(pointSlice[1].(string), 64)
				if err != nil {
					return nil, err
				}
				pointSlice[1] = number
				points[i] = pointSlice
			}
		default:
			points[i] = pointSlice
		}
	}
	return points, nil
}
