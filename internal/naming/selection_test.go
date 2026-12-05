package naming

import (
	"encoding/json"
	"reflect"
	"testing"
)

// Derived from Personal-Tools Tests/test_name_shared.py VECTORS_JSON.
// Refresh only against the authoritative pinned fixture.
const sharedNameVectors = `[{"id":"primary","candidates":[{"subject":"Clinical Notes","qualifier":"v1","evidence":"supplied evidence","subject_fit":3,"qualifier_fit":2},{"subject":"Notes","qualifier":"","evidence":"supplied evidence","subject_fit":1,"qualifier_fit":0}],"policy":{"occupied":[],"separator":" ","suffix":".md","max_length":80,"forbidden":":/\\"},"expected":{"status":"SELECTED","name":"Clinical Notes v1.md","alternatives":["Clinical Notes v1.md"],"reason":"BEST_ADMITTED_NAME"}},{"id":"collision","candidates":[{"subject":"Clinical Notes","qualifier":"v1","evidence":"supplied evidence","subject_fit":3,"qualifier_fit":2},{"subject":"Clinical Notes","qualifier":"v2","evidence":"supplied evidence","subject_fit":3,"qualifier_fit":2}],"policy":{"occupied":["CLINICAL NOTES V1.MD"],"separator":" ","suffix":".md","max_length":80,"forbidden":":/\\"},"expected":{"status":"SELECTED","name":"Clinical Notes v2.md","alternatives":["Clinical Notes v2.md"],"reason":"BEST_ADMITTED_NAME"}},{"id":"ambiguous","candidates":[{"subject":"Clinical Notes","qualifier":"v1","evidence":"supplied evidence","subject_fit":3,"qualifier_fit":2},{"subject":"Counselling Notes","qualifier":"v1","evidence":"supplied evidence","subject_fit":3,"qualifier_fit":2}],"policy":{"occupied":[],"separator":" ","suffix":".md","max_length":80,"forbidden":":/\\"},"expected":{"status":"OPEN","name":null,"alternatives":["Clinical Notes v1.md","Counselling Notes v1.md"],"reason":"AMBIGUOUS_SUBJECT"}},{"id":"tied","candidates":[{"subject":"Clinical Notes","qualifier":"v1","evidence":"supplied evidence","subject_fit":3,"qualifier_fit":2},{"subject":"Clinical Notes","qualifier":"v2","evidence":"supplied evidence","subject_fit":3,"qualifier_fit":2}],"policy":{"occupied":[],"separator":" ","suffix":".md","max_length":80,"forbidden":":/\\"},"expected":{"status":"OPEN","name":null,"alternatives":["Clinical Notes v1.md","Clinical Notes v2.md"],"reason":"TIED_NAMES"}},{"id":"blocked","candidates":[{"subject":"Clinical Notes","qualifier":"v1","evidence":"supplied evidence","subject_fit":3,"qualifier_fit":2},{"subject":"X","qualifier":"","evidence":"supplied evidence","subject_fit":1,"qualifier_fit":0}],"policy":{"occupied":[],"separator":" ","suffix":".md","max_length":5,"forbidden":":/\\"},"expected":{"status":"BLOCKED","name":null,"alternatives":[],"reason":"NO_ADMISSIBLE_PRIMARY_NAME"}},{"id":"conflict","candidates":[{"subject":"Clinical Notes","qualifier":"v1","evidence":"supplied evidence","subject_fit":3,"qualifier_fit":2},{"subject":"Clinical Notes","qualifier":"v1","evidence":"supplied evidence","subject_fit":3,"qualifier_fit":1}],"policy":{"occupied":[],"separator":" ","suffix":".md","max_length":80,"forbidden":":/\\"},"expected":{"status":"CONFLICT","name":null,"alternatives":[],"reason":"INCONSISTENT_RENDERED_CANDIDATE"}},{"id":"empty","candidates":[],"policy":{"occupied":[],"separator":" ","suffix":".md","max_length":80,"forbidden":":/\\"},"expected":{"status":"OPEN","name":null,"alternatives":[],"reason":"NO_GROUNDED_CANDIDATES"}},{"id":"shorter","candidates":[{"subject":"Clinical Notes","qualifier":"version 1","evidence":"supplied evidence","subject_fit":3,"qualifier_fit":2},{"subject":"Clinical Notes","qualifier":"v1","evidence":"supplied evidence","subject_fit":3,"qualifier_fit":2}],"policy":{"occupied":[],"separator":" ","suffix":".md","max_length":80,"forbidden":":/\\"},"expected":{"status":"SELECTED","name":"Clinical Notes v1.md","alternatives":["Clinical Notes v1.md"],"reason":"BEST_ADMITTED_NAME"}},{"id":"forbidden","candidates":[{"subject":"Clinical/Notes","qualifier":"v1","evidence":"supplied evidence","subject_fit":3,"qualifier_fit":2}],"policy":{"occupied":[],"separator":" ","suffix":".md","max_length":80,"forbidden":":/\\"},"expected":{"status":"BLOCKED","name":null,"alternatives":[],"reason":"NO_ADMISSIBLE_PRIMARY_NAME"}}]`

func TestSharedNameVectors(t *testing.T) {
	var vectors []struct {
		ID string `json:"id"`
		Candidates []SelectionCandidate `json:"candidates"`
		Policy SelectionPolicy `json:"policy"`
		Expected SelectionResult `json:"expected"`
	}
	if err:=json.Unmarshal([]byte(sharedNameVectors),&vectors);err!=nil {t.Fatal(err)}
	for _,v:=range vectors {
		t.Run(v.ID,func(t *testing.T){
			got,err:=SelectASCIICandidate(v.Candidates,v.Policy)
			if err!=nil||!reflect.DeepEqual(got,v.Expected){t.Fatalf("got %#v, expected %#v, error %v",got,v.Expected,err)}
		})
	}
}
func TestSelectionRejectsUnsupportedUnicode(t *testing.T) {
	_,err:=SelectASCIICandidate([]SelectionCandidate{{Subject:"Café",Evidence:"evidence",SubjectFit:3}},SelectionPolicy{MaxLength:80})
	if err==nil {t.Fatal("unsupported Unicode accepted")}
}
