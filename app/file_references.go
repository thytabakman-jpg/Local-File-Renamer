package main

import (
    "context"
    "errors"
    "fmt"
    "io"
    "net/url"
    "os"
    "path/filepath"
    "regexp"
    "strings"
    "unicode/utf8"
)

const referenceFileLimit = 500
const referenceByteLimit = 256<<10
const referenceTotalLimit = 16<<20

// Advisory discovery of simple inline Markdown links and images. This is not
// a general Markdown parser, nor an authorization to rewrite a reference.
// Unsupported constructs and unscanned files cannot establish absence.
var inlineRelativeReference = regexp.MustCompile(`\]\((<[^>\r\n]+>|[^\s()<>]+)\)`)

func relativeMarkdownTargets(root,source,text string)[]string{
    seen:=map[string]bool{}
    var result []string
    for _,m:=range inlineRelativeReference.FindAllStringSubmatch(text,-1){
        raw:=strings.Trim(m[1],"<>")
        u,err:=url.Parse(raw)
        if err!=nil||u.Scheme!=""||u.Host!=""||u.Path==""||strings.HasPrefix(u.Path,"/")||strings.Contains(u.Path,"\\"){continue}
        path:=filepath.FromSlash(u.Path)
        if filepath.IsAbs(path)||filepath.VolumeName(path)!=""{continue}
        target:=filepath.Clean(filepath.Join(filepath.Dir(source),path))
        if !within(root,target)||seen[target]{continue}
        seen[target]=true
        result=append(result,target)
    }
    return result
}

func (a *application) checkFileReferences(ctx context.Context,job string,index int)(chatReply,error){
    a.mu.Lock()
    defer a.mu.Unlock()
    if a.v.Busy||a.v.Closing||job==""||a.s==nil||a.v.Job!=job{return chatReply{},errors.New("Select an idle saved run first")}
    s:=a.s
    if index<0||index>=s.fileCount||index>=len(s.plans)||s.manifest.Items[index].Skip{return chatReply{},errors.New("Choose an assessed file from the run")}
    target:=s.currentPath(s.manifest.Items[index].Path,index)
    if err:=safeParent(s.manifest.Root,target);err!=nil{return chatReply{},err}
    targetStamp,err:=fingerprint(target);if err!=nil||targetStamp.Dir{return chatReply{},errors.New("Selected file is unavailable")}
    if err:=validateRoot(s.manifest.Root);err!=nil{return chatReply{},err}
    root,err:=os.OpenRoot(s.manifest.Root);if err!=nil{return chatReply{},err};defer root.Close()
    scanned,skipped,eligible,attempted,totalBytes:=0,0,0,0,0
    var inbound,outbound []string
    relative:=func(path string)string{rel,err:=filepath.Rel(s.manifest.Root,path);if err!=nil{return filepath.Base(path)};return rel}
    for i:=0;i<s.fileCount;i++{
        if err:=ctx.Err();err!=nil{return chatReply{},err}
        item:=s.manifest.Items[i]
        if !strings.EqualFold(extension(item.Path),".md"){continue}
        eligible++
        if item.Skip||attempted>=referenceFileLimit||totalBytes>=referenceTotalLimit{skipped++;continue}
        attempted++
        path:=s.currentPath(item.Path,i)
        if safeParent(s.manifest.Root,path)!=nil{skipped++;continue}
        st,err:=fingerprint(path);if err!=nil||st.Dir||st.Size>referenceByteLimit||st.Size>int64(referenceTotalLimit-totalBytes){skipped++;continue}
        rel,err:=filepath.Rel(s.manifest.Root,path);if err!=nil{skipped++;continue}
        file,err:=root.Open(rel);if err!=nil{skipped++;continue}
        data,err:=io.ReadAll(io.LimitReader(contextReader{ctx,file},referenceByteLimit+1))
        _=file.Close()
        totalBytes+=len(data)
        after,statErr:=fingerprint(path)
        if err!=nil||statErr!=nil||after!=st||len(data)>referenceByteLimit||!utf8.Valid(data){skipped++;continue}
        scanned++
        for _,dest:=range relativeMarkdownTargets(s.manifest.Root,path,string(data)){
            if samePath(dest,target)&&!samePath(path,target){inbound=append(inbound,relative(path))}
            if samePath(path,target)&&!samePath(dest,target)&&len(outbound)<100{outbound=append(outbound,relative(dest))}
        }
    }
    after,err:=fingerprint(target);if err!=nil||after!=targetStamp{return chatReply{},errors.New("Selected file changed during reference discovery")}
    groups:=[]chatResultGroup{}
    if len(inbound)>0{groups=append(groups,chatResultGroup{Label:"Possible incoming references (up to 100 shown)",Files:inbound[:min(100,len(inbound))]})}
    if len(outbound)>0{groups=append(groups,chatResultGroup{Label:"Possible outgoing references (up to 100 shown)",Files:outbound})}
    return chatReply{Message:fmt.Sprintf("Reference review for %s: inspected %d of %d inventoried Markdown files; %d skipped; %d possible incoming references. Simple inline relative links only, including possible code examples; other formats, reference definitions, complex syntax and files outside this scan are not covered. No changes made. An empty result does not establish that moving this file is safe.",relative(target),scanned,eligible,skipped,len(inbound)),Groups:groups},nil
}
