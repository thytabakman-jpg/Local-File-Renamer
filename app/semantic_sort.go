package main

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

// Review heuristics, not calibrated probabilities. Never authorize a move.
const semanticSortMinMembers = 3
const semanticSortMinScore = 0.65
const semanticSortMinMargin = 0.08
const semanticSortMaxFiles = 2000
const semanticSortMaxQueries = 500

type semanticSortProposal struct {
	query semanticDocument
	target semanticFolderScore
	runnerUp float64
	witnesses []semanticDocument
}

func semanticSortEligible(s *session, i int) bool {
	if i < s.applyThrough || i >= s.fileCount || i >= len(s.plans) || s.excluded[i] || s.autoCompleted[i] { return false }
	p := s.plans[i]
	return p.Type == "plan" && p.Move == nil && p.Decision == "Needs review" && p.Stamp.ID != "" && !s.manifest.Items[i].Skip && s.outcomes[i].Type == ""
}

func semanticSortWinner(query semanticMember, scores []semanticFolderScore) (semanticFolderScore, float64, bool) {
	if len(scores) < 2 { return semanticFolderScore{}, 0, false }
	best, runner := scores[0], scores[1].Score
	if samePath(best.Folder, query.Folder) || best.Members < semanticSortMinMembers ||
		best.Score < semanticSortMinScore || best.Score-runner < semanticSortMinMargin { return best, runner, false }
	return best, runner, true
}

func semanticDocumentCurrent(s *session, d semanticDocument) bool {
	rec, path, state := s.currentRunEvidence(d.index)
	return state == "" && samePath(path,d.member.Path) && rec.Stamp == d.stamp &&
		rec.FileID == d.member.FileID && strings.Join(semanticSegments(rec.Evidence),"\x00") == strings.Join(d.segments,"\x00")
}

// Use the saved opted-in evidence. Collect and embed once for all unresolved
// rows; preserve ordinary lexical and generative proposals.
func semanticSortCandidates(ctx context.Context, s *session,
	embed func(context.Context, []semanticDocument)(map[string]semanticVector,int,int,error)) ([]semanticSortProposal,int,error) {
	if s.fileCount > semanticSortMaxFiles {
		return nil,0,fmt.Errorf("Semantic refinement is limited to %d file entries per run; narrow the scan scope",semanticSortMaxFiles)
	}
	var documents []semanticDocument
	queryCount := 0
	for i:=0;i<s.fileCount;i++ {
		if err:=ctx.Err();err!=nil{return nil,0,err}
		rec,path,state:=s.currentRunEvidence(i)
		if state!=""{continue}
		segments:=semanticSegments(rec.Evidence)
		if len(segments)==0{continue}
		if semanticSortEligible(s,i){queryCount++}
		documents=append(documents,semanticDocument{member:semanticMember{FileID:rec.FileID,Path:path,Folder:filepath.Dir(path)},index:i,stamp:rec.Stamp,segments:segments})
	}
	if queryCount==0{return nil,0,nil}
	if queryCount>semanticSortMaxQueries{return nil,queryCount,fmt.Errorf("More than %d unresolved files have saved text; narrow the scan scope",semanticSortMaxQueries)}
	sort.Slice(documents,func(i,j int)bool{return documents[i].member.Path<documents[j].member.Path})
	counts:=map[string]int{}
	seen:=map[string]bool{}
	samples:=map[string]bool{}
	var profiles []semanticDocument
	for _,d:=range documents{
		identity:=d.member.Folder+"\x00"+d.member.FileID
		signature:=d.member.Folder+"\x00"+semanticInputKey(strings.Join(d.segments,"\x00"))
		if seen[identity]||samples[signature]||counts[d.member.Folder]>=maxFolderSamples{continue}
		seen[identity],samples[signature]=true,true
		counts[d.member.Folder]++
		profiles=append(profiles,d)
	}
	if len(counts)<2{return nil,queryCount,nil}
	docs:=append([]semanticDocument(nil),profiles...)
	for _,d:=range documents{if semanticSortEligible(s,d.index){docs=append(docs,d)}}
	vectors,_,_,err:=embed(ctx,docs)
	if err!=nil{return nil,queryCount,err}
	fill:=func(d semanticDocument)(semanticDocument,bool){
		if !semanticDocumentCurrent(s,d){return d,false}
		for _,input:=range d.segments{
			v,ok:=vectors[semanticInputKey(input)]
			if !ok||len(v)!=embeddingDimension{return d,false}
			d.member.Vectors=append(d.member.Vectors,v)
		}
		return d,true
	}
	var admitted []semanticDocument
	for _,d:=range profiles{if m,ok:=fill(d);ok{admitted=append(admitted,m)}}
	var proposals []semanticSortProposal
	for _,d:=range documents{
		if err:=ctx.Err();err!=nil{return nil,queryCount,err}
		if !semanticSortEligible(s,d.index){continue}
		q,ok:=fill(d);if !ok{continue}
		var members []semanticMember
		witnessByPath:=map[string]semanticDocument{}
		for _,m:=range admitted{
			if m.member.FileID==q.member.FileID||strings.Join(m.segments,"\x00")==strings.Join(q.segments,"\x00"){continue}
			members=append(members,m.member)
			witnessByPath[m.member.Path]=m
		}
		scores:=rankSemanticFolders(q.member,members)
		best,runner,ok:=semanticSortWinner(q.member,scores);if !ok{continue}
		p:=semanticSortProposal{query:q,target:best,runnerUp:runner}
		for _,score:=range scores[:2]{
			for _,path:=range score.Witnesses{p.witnesses=append(p.witnesses,witnessByPath[path])}
		}
		proposals=append(proposals,p)
	}
	return proposals,queryCount,nil
}

func (s *session) semanticMoveRecord(p semanticSortProposal) (record,bool) {
	i:=p.query.index
	if !semanticSortEligible(s,i)||!semanticDocumentCurrent(s,p.query){return record{},false}
	for _,w:=range p.witnesses{if !semanticDocumentCurrent(s,w){return record{},false}}
	prior:=s.plans[i]
	if prior.Stamp!=p.query.stamp||!within(s.manifest.Root,p.target.Folder){return record{},false}
	inScope:=samePath(s.manifest.Root,p.target.Folder)
	for _,item:=range s.manifest.Items{if item.Folder&&!item.Skip&&samePath(item.Path,p.target.Folder){inScope=true;break}}
	if !inScope{return record{},false}
	check:=prior.Inspection
	check.AIContribution=joinNote(check.AIContribution,"Local semantic folder evidence")
	reason:=fmt.Sprintf("Semantic review suggestion: %s scored %.3f versus %.3f for the next folder; %d distinct destination members. Review before applying; similarity is not destination correctness.",filepath.Base(p.target.Folder),p.target.Score,p.runnerUp,p.target.Members)
	d:=decision{Name:filepath.Base(prior.Path),Folder:p.target.Folder,Reason:joinNote(prior.Reason,reason),Inspection:check}
	r:=s.buildMoveSuggestion(i,d,p.query.stamp,true)
	if r.Move==nil||r.Move.NewFolder{return record{},false}
	return r,true
}

func (a *application) startSemanticSort(job string, revision uint64) error {
	select{case a.chat.slot<-struct{}{}:default:return errors.New("The local model is busy")}
	a.mu.Lock()
	s,err:=a.editable(job,revision)
	if err==nil&&(a.v.Busy||s.manifest.Operation!=scanMove||len(s.plans)!=len(s.manifest.Items)||len(s.moves)!=0||s.applyThrough!=0){
		err=errors.New("Select a completed Sorter preview before applying or undoing moves")
	}
	if err==nil&&!s.settings().Cache.KeepRunEvidence{err=errors.New("Enable Keep searchable sampled evidence in Settings, save the profile and run Sorter again")}
	if err!=nil{a.mu.Unlock();<-a.chat.slot;return err}
	opts:=s.settings()
	ctx:=a.begin("semantic-sort")
	a.mu.Unlock()
	go func(){
		a.chat.closeModel()
		proposals,count,err:=semanticSortCandidates(ctx,s,func(ctx context.Context,docs []semanticDocument)(map[string]semanticVector,int,int,error){
			return a.embedSemanticDocuments(ctx,opts,s,docs)
		})
		added:=0
		if err==nil{
			a.mu.Lock()
			for _,p:=range proposals{
				if err=ctx.Err();err!=nil{break}
				if r,ok:=s.semanticMoveRecord(p);ok{
					if err=s.append(r);err!=nil{break};added++
				}
			}
			a.mu.Unlock()
		}
		a.finish(err)
		if err==nil{
			a.mu.Lock()
			if a.s==s&&!a.v.Busy{a.v.Message=fmt.Sprintf("Semantic refinement reviewed %d unresolved files and added %d move suggestions. No files were moved.",count,added)}
			a.mu.Unlock()
		}
		<-a.chat.slot
	}()
	return nil
}
