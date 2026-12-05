package settings

import (
	"encoding/json"
	"testing"
)

func TestValidateFieldsPreservesSchemaChecks(t *testing.T) {
	min, max := 1, 4
	specs := map[string]FieldSpec{
		"scan.mode":    {Label: "Mode", Values: []string{"review", "preview"}},
		"scan.workers": {Label: "Workers", Min: &min, Max: &max},
	}
	for _, c := range []struct {
		mode, workers string
		want          string
	}{
		{`"review"`, "1", ""},
		{`"preview"`, "4", ""},
		{`"automatic"`, "2", "Mode has an unsupported value"},
		{`"review"`, "5", "Workers must be between 1 and 4"},
		{`"review"`, `"2"`, "Workers must be between 1 and 4"},
		{`"review"`, "", `Missing setting "scan.workers"`},
	} {
		fields := map[string]json.RawMessage{"mode": json.RawMessage(c.mode)}
		if c.workers != "" {
			fields["workers"] = json.RawMessage(c.workers)
		}
		err := ValidateFields(map[string]map[string]json.RawMessage{"scan": fields}, specs)
		if c.want == "" && err != nil || c.want != "" && (err == nil || err.Error() != c.want) {
			t.Fatalf("%+v: got %v", c, err)
		}
	}
}
