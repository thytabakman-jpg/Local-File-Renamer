package naming

import (
	"errors"
	"sort"
	"strings"
)

// SelectionCandidate contains host-declared evidence and ordinal fit, not
// model-derived probability. This pilot admits printable ASCII only.
type SelectionCandidate struct {
	Subject string `json:"subject"`
	Qualifier string `json:"qualifier"`
	Evidence string `json:"evidence"`
	SubjectFit int `json:"subject_fit"`
	QualifierFit int `json:"qualifier_fit"`
}
type SelectionPolicy struct {
	Occupied []string `json:"occupied"`
	Separator string `json:"separator"`
	Suffix string `json:"suffix"`
	MaxLength int `json:"max_length"`
	Forbidden string `json:"forbidden"`
}
type SelectionResult struct {
	Status string `json:"status"`
	Name *string `json:"name"`
	Alternatives []string `json:"alternatives"`
	Reason string `json:"reason"`
}

func printableASCII(s string) bool {
	for i:=0;i<len(s);i++ { if s[i]<32 || s[i]>126 {return false} }
	return true
}

// SelectASCIICandidate is a bounded projection of Personal-Tools Name.
// Unicode, full diagnostic rows, Windows path validation, evidence generation
// and filesystem mutation are outside this contract. No existing naming path
// calls the pilot until a separate application integration witness exists.
func SelectASCIICandidate(cs []SelectionCandidate, p SelectionPolicy) (SelectionResult, error) {
	result := func(status, reason string, names map[string]bool) SelectionResult {
		r := SelectionResult{Status: status, Reason: reason, Alternatives: []string{}}
		for name := range names {
			r.Alternatives = append(r.Alternatives, name)
		}
		sort.Strings(r.Alternatives)
		if status == "SELECTED" {
			r.Name = &r.Alternatives[0]
		}
		return r
	}
	if p.MaxLength<1 || !printableASCII(p.Separator) || !printableASCII(p.Suffix) || !printableASCII(p.Forbidden) {return SelectionResult{},errors.New("invalid or unsupported selection policy")}
	occupied:=map[string]bool{}
	for _,s:=range p.Occupied {
		if !printableASCII(s) || strings.TrimSpace(s)=="" {return SelectionResult{},errors.New("invalid or unsupported occupied name")}
		occupied[strings.ToLower(s)]=true
	}
	type identity struct { subject string; sf,qf int }
	type row struct { c SelectionCandidate; name string; feasible bool }
	seen:=map[string]identity{}
	rows:=[]row{}
	highest:=0
	for _,c:=range cs {
		if !printableASCII(c.Subject)||!printableASCII(c.Qualifier)||!printableASCII(c.Evidence)||strings.TrimSpace(c.Subject)==""||strings.TrimSpace(c.Evidence)==""||strings.TrimSpace(c.Subject)!=c.Subject||strings.TrimSpace(c.Qualifier)!=c.Qualifier||c.SubjectFit<1||c.SubjectFit>3||c.QualifierFit<0||c.QualifierFit>2||(c.Qualifier!="")!=(c.QualifierFit!=0){return SelectionResult{},errors.New("invalid or unsupported candidate")}
		n:=c.Subject
		if c.Qualifier!="" {n+=p.Separator+c.Qualifier}
		n+=p.Suffix
		key:=strings.ToLower(n)
		id:=identity{strings.ToLower(c.Subject),c.SubjectFit,c.QualifierFit}
		if old,ok:=seen[key];ok&&old!=id {return result("CONFLICT","INCONSISTENT_RENDERED_CANDIDATE",nil),nil}
		seen[key]=id
		rows=append(rows,row{c,n,len(n)<=p.MaxLength&&!strings.ContainsAny(n,p.Forbidden)&&!occupied[key]})
		if c.SubjectFit>highest {highest=c.SubjectFit}
	}
	if len(rows)==0 {return result("OPEN","NO_GROUNDED_CANDIDATES",nil),nil}
	subjects:=map[string]bool{}
	primaryNames:=map[string]bool{}
	for _,r:=range rows {if r.c.SubjectFit==highest {subjects[strings.ToLower(r.c.Subject)]=true;primaryNames[r.name]=true}}
	if len(subjects)>1 {return result("OPEN","AMBIGUOUS_SUBJECT",primaryNames),nil}
	names:=map[string]bool{}
	bestQualifierFit, bestNameLength := -1, 0
	for _,r:=range rows {
		if r.c.SubjectFit!=highest||!r.feasible {continue}
		qualifierFit, nameLength := r.c.QualifierFit, len(r.name)
		if qualifierFit > bestQualifierFit || (qualifierFit == bestQualifierFit && nameLength < bestNameLength) {
			bestQualifierFit, bestNameLength = qualifierFit, nameLength
			names = map[string]bool{}
		}
		if qualifierFit == bestQualifierFit && nameLength == bestNameLength {
			names[r.name] = true
		}
	}
	if len(names) == 0 {
		return result("BLOCKED", "NO_ADMISSIBLE_PRIMARY_NAME", nil), nil
	}
	if len(names) > 1 {
		return result("OPEN", "TIED_NAMES", names), nil
	}
	return result("SELECTED", "BEST_ADMITTED_NAME", names), nil
}
