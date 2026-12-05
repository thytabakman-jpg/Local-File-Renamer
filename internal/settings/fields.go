// Package settings validates declared field schemas without profile persistence.
package settings

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

type FieldSpec struct {
	Label  string   `json:"label"`
	Min    *int     `json:"min,omitempty"`
	Max    *int     `json:"max,omitempty"`
	Values []string `json:"values,omitempty"`
}

// ValidateFields checks presence, choice membership and numeric ranges.
func ValidateFields(groups map[string]map[string]json.RawMessage, specs map[string]FieldSpec) error {
	for field, spec := range specs {
		group, key, _ := strings.Cut(field, ".")
		raw, exists := groups[group][key]
		if !exists {
			return fmt.Errorf("Missing setting %q", field)
		}
		if len(spec.Values) != 0 {
			var value string
			if json.Unmarshal(raw, &value) != nil || !slices.Contains(spec.Values, value) {
				return fmt.Errorf("%s has an unsupported value", spec.Label)
			}
		}
		if spec.Min != nil {
			var value float64
			if json.Unmarshal(raw, &value) != nil || value < float64(*spec.Min) || value > float64(*spec.Max) {
				return fmt.Errorf("%s must be between %d and %d", spec.Label, *spec.Min, *spec.Max)
			}
		}
	}
	return nil
}
