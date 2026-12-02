package main

import (
	"strings"
	"testing"
)

func TestCompileInspiredTextRelationshipPreservesResiduals(t *testing.T){
	a:="one two three four five six seven eight"
	b:="one two three four five six nine ten"
	r:=compareTextUnits(strings.Fields(a),strings.Fields(b))
	if r.SharedUnits!=4||r.LeftUnits!=6||r.RightUnits!=6{t.Fatalf("incorrect unit counts: %+v",r)}
	v:=classifyCompleteTextRelationship("Study v1.txt","Study v2.txt",a,b)
	if v.Recommendation!="Keep both as versions"||!strings.Contains(v.Detail,"2 unique to the first"){t.Fatal(v)}
	p:=classifyCompleteTextRelationship("Study v1.txt","Unrelated v2.txt",a,b)
	if p.Recommendation!="Keep both for review"{t.Fatal(p)}
}
