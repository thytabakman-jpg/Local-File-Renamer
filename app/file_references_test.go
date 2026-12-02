package main

import (
    "path/filepath"
    "testing"
)

func TestRelativeMarkdownReferenceScope(t *testing.T){
    root:=t.TempDir()
    src:=filepath.Join(root,"notes","index.md")
    text:="[one](../assets/one%20file.md#heading) ![image](../assets/a.png) [repeat](../assets/a.png) [web](https://example.com/x) [outside](../../secret.md) [anchor](#local) [absolute](/tmp/file)"
    got:=relativeMarkdownTargets(root,src,text)
    if len(got)!=2||!samePath(got[0],filepath.Join(root,"assets","one file.md"))||!samePath(got[1],filepath.Join(root,"assets","a.png")){t.Fatal(got)}
}
