package main

import (
    "context"
    "fmt"
    "testing"
)

// Synthetic held-out examples: reference passages are independent of queries.
// No user files are needed, and no threshold is tuned on the release test set.
func evaluatePackagedFolderRanking(t *testing.T,ctx context.Context,m *localModel){
    type sample struct{folder,text string}
    anchors:=[]sample{
        {"Clinical","Cognitive behavioural interventions for anxiety and panic symptoms."},
        {"Clinical","A therapist supports clients with emotional regulation and depression."},
        {"Clinical","Counselling treatment planning, therapeutic alliance and coping strategies."},
        {"Engineering","Lubricate bearings and inspect industrial machine components."},
        {"Engineering","Metal cutting tools, milling operations and workshop equipment."},
        {"Engineering","Preventive maintenance for motors, shafts and mechanical assemblies."},
        {"Accounting","Prepare balance sheets, reconcile accounts and track expenses."},
        {"Accounting","Financial statements, audit controls and revenue recognition."},
        {"Accounting","Bookkeeping records, invoices, tax liabilities and budgets."},
        {"Sparse archives","Handwritten family genealogy and historical census records."},
        {"Mixed office","Notes on therapist scheduling and clinic room availability."},
        {"Mixed office","Workshop equipment purchase orders and vendor correspondence."},
        {"Mixed office","Monthly office cash receipts and administrative expense records."},
    }
    queries:=[]sample{
        {"Clinical","Psychotherapy approaches to managing excessive worry and low mood."},
        {"Clinical","Helping patients develop skills to manage distress during treatment."},
        {"Engineering","Replacing a damaged gearbox and checking alignment of rotating parts."},
        {"Engineering","Safe operation and servicing of a lathe in a manufacturing shop."},
        {"Accounting","Reconciling the general ledger against bank transactions."},
        {"Accounting","Reporting income and assets at the end of a fiscal period."},
        {"","A recipe for roast vegetables with garlic and olive oil."},
        {"","A travel itinerary for visiting museums and parks."},
        {"","Counselling service expenses, therapeutic equipment procurement and clinic accounts."},
        {"","Anxiety symptoms described alongside preventive maintenance for factory machinery."},
        {"Sparse archives","Tracing ancestors through historical family records and parish registers."},
        {"Clinical","A clinical treatment record with a short administrative billing note."},
        {"Engineering","Maintenance procedures with a small budget appendix for spare parts."},
        {"Accounting","A financial audit report with a passing reference to a clinical department."},
    }
    all:=append(append([]sample(nil),anchors...),queries...)
    vectors:=make([]semanticVector,0,len(all))
    for i:=0;i<len(all);i+=embeddingBatchSize{
        var batch []string
        for _,x:=range all[i:min(i+embeddingBatchSize,len(all))]{batch=append(batch,x.text)}
        v,err:=m.embedSemanticBatch(ctx,batch);if err!=nil{t.Fatal(err)}
        vectors=append(vectors,v...)
    }
    members:=make([]semanticMember,0,len(anchors))
    for i,x:=range anchors{members=append(members,semanticMember{FileID:fmt.Sprint(i),Path:fmt.Sprint(i),Folder:x.folder,Vectors:[]semanticVector{vectors[i]}})}
    policies:=[]semanticReviewPolicy{defaultSemanticReviewPolicy(),{.60,.04,3},{.70,.12,3},{.80,.15,3}}
    type totals struct{correct,wrong,deferred,unknownAccepted,ambiguousAccepted,sparseAccepted int}
    results:=make([]totals,len(policies))
    topCorrect,known:=0,0
    for i,x:=range queries{
        q:=semanticMember{FileID:fmt.Sprintf("query-%d",i),Folder:"Inbox",Vectors:[]semanticVector{vectors[len(anchors)+i]}}
        scores:=rankSemanticFolders(q,members)
        if len(scores)!=5{t.Fatal("missing reference profiles",scores)}
        if x.folder!=""{known++;if scores[0].Folder==x.folder{topCorrect++}}
        t.Logf("held-out case %d expected=%q top=%s %.3f runner=%s %.3f",i,x.folder,scores[0].Folder,scores[0].Score,scores[1].Folder,scores[1].Score)
        for j,p:=range policies{
            d:=p.evaluate(q,scores,nil)
            r:=&results[j]
            switch{
            case !d.proposed():r.deferred++
            case x.folder=="" && i>=8:r.ambiguousAccepted++
            case x.folder=="":r.unknownAccepted++
            case x.folder=="Sparse archives":r.sparseAccepted++
            case d.best.Folder==x.folder:r.correct++
            default:r.wrong++
            }
        }
    }
    t.Logf("held-out known-topic top-1 accuracy %d/%d; synthetic clean, mixed, ambiguous, sparse and out-of-scope corpus only",topCorrect,known)
    for i,p:=range policies{
        r:=results[i]
        t.Logf("threshold=%.2f margin=%.2f witnesses=%d correct=%d wrong=%d out_of_scope_accepted=%d ambiguous_accepted=%d sparse_accepted=%d deferred=%d/%d",p.minimum,p.margin,p.support,r.correct,r.wrong,r.unknownAccepted,r.ambiguousAccepted,r.sparseAccepted,r.deferred,len(queries))
        if r.correct+r.wrong+r.unknownAccepted+r.ambiguousAccepted+r.sparseAccepted+r.deferred!=len(queries){t.Fatal("incomplete evaluation")}
    }
    // This is a characterization experiment, not an accuracy certification.
    // Production thresholds remain unchanged until representative validation.
}
