// Single UI client of the same narrow controller exposed through MCP.
(() => {
  const $ = id => document.getElementById("gm-" + id);
  let state = {}, detailOffset = 0, jobOffset = 0, receiptOffset = 0, currentRun = "", waiting = false, choicePage = [], interactionError = "";
  const text = (id,value) => { $(id).textContent = value == null ? "" : typeof value === "string" ? value : JSON.stringify(value,null,2); };
  async function request(action,fields={}) {
    const response = await fetch("/api/github-migration", {method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({action,...fields})});
    if (!response.ok) throw new Error((await response.text()).trim());
    return response.json();
  }
  async function handle(fn, clearError=true) {
    if (waiting) return;
    waiting = true;
    if (clearError) interactionError="";
    try { await fn(); } catch (error) { interactionError=error.message; text("error",interactionError); }
    finally { waiting=false; }
  }
  const value = name => $(name).value.trim();
  function fields() {
    return {source:value("source"),destination:value("destination"),source_branch:value("source-branch")||"main",destination_branch:value("destination-branch")||"main",source_base:$("source-base").value,destination_base:$("destination-base").value,selections:$("selection").value.split(/\r?\n/).filter(s=>s!==""),disposition:value("disposition"),allow_history_index:$("history-index").checked,history_mode:value("history-mode")||"native",expected_count:Number(value("expected-count")||0),omit_readme_history:$("omit-readme-history").checked};
  }
  function browseMatches() {
    const f=fields(), r=state.result;
    return r?.browse_source===f.source && r?.browse_branch===f.source_branch && r?.browse_base===f.source_base;
  }
  function render(next) {
    state=next;
    const preview=next.result?.preview || null;
    text("requirements", "Engine: "+(next.engine_ready?"verified":"import v3.2 ZIP")+
      " · Python: "+(next.python_found?"found":"missing")+" · Git: "+(next.git_found?"found":"missing")+" · GitHub CLI: "+(next.gh_found?"found":"missing"));
    text("progress", [next.operation,next.active?"Running":"Idle",next.job,next.progress].filter(Boolean).join(" · "));
    text("error",interactionError || next.error || "");
    text("receipt",next.result || {});
    if (currentRun!==next.run) {
      currentRun=next.run; detailOffset=0;
      $("detail-field").replaceChildren();
      $("detail-rows").replaceChildren();
      $("browse-paths").replaceChildren();
      choicePage=[];
    }
    const choices=Object.keys(next.detail_fields || {});
    if (choices.join("|")!==Array.from($("detail-field").options).map(o=>o.value).join("|")) {
      const prior=$("detail-field").value;
      $("detail-field").replaceChildren(...choices.map(k=>new Option(k+" ("+next.detail_fields[k]+")",k)));
      if (choices.includes(prior)) $("detail-field").value=prior;
      detailOffset=0;
      $("detail-rows").replaceChildren();
    }
    const busy=next.active || next.closing;
    for (const name of ["probe","browse","prepare","inspect","import","resume","resolve","publish","finalize"]) $(name).disabled=busy || (!next.engine_ready && name!=="import");
    const phase=next.result?.status?.phase;
    const ambiguity=next.result?.status?.ambiguity;
    $("resume").disabled ||= !next.job || !!preview || !!ambiguity || !["BLOCKED","PAUSED","PREPARING","NO_RECORD"].includes(phase);
    $("resolve").disabled ||= !next.job || !ambiguity;
    $("publish").disabled ||= !preview?.approval || !next.job || !["READY","PUBLISH_PENDING","DESTINATION_VERIFIED_SOURCE_PENDING","COPY_VERIFIED_WEB_HISTORY_PENDING"].includes(phase);
    $("finalize").disabled ||= !preview?.approval || !next.job || !["DESTINATION_VERIFIED_SOURCE_PENDING","COPY_VERIFIED_WEB_HISTORY_PENDING","SOURCE_WRITE_PENDING","SOURCE_RECONCILIATION_REQUIRED"].includes(phase);
    $("pause").disabled=!next.active || !["prepare","resume","resolve"].includes(next.operation);
    $("details").disabled=busy || !choices.length;
    $("detail-next").disabled=busy || !detailOffset;
    $("browse-use").disabled=busy || !browseMatches() || !$("browse-paths").options.length;
    if (ambiguity) {
      const vals=["","new-file",...choicePage];
      if (vals.join("|")!==Array.from($("choice").options).map(o=>o.value).join("|")) {
        const prior=$("choice").value;
        $("choice").replaceChildren(...vals.map(v=>new Option(v===""?"Choose known relationship":v==="new-file"?"Independent new file":v,v)));
        if (vals.includes(prior)) $("choice").value=prior;
      }
    } else $("choice").replaceChildren();
  }
  async function refresh() { render(await request("status")); }
  window.refreshGitHubMigration = () => handle(refresh,false);
  setInterval(() => { if (!$("view").hidden && !waiting) handle(refresh,false); },1500);
  $("import").onclick=()=>handle(async()=>{
    const file=$("archive").files[0]; if (!file) throw new Error("Choose GitHub Migrator v3.2.zip");
    const response=await fetch("/api/github-engine",{method:"POST",body:file});
    if (!response.ok) throw new Error((await response.text()).trim());
    await refresh();
  });
  $("probe").onclick=()=>handle(async()=>render(await request("probe")));
  $("browse").onclick=()=>handle(async()=>render(await request("browse",fields())));
  $("prepare").onclick=()=>handle(async()=>{
    const f=fields(); if (!f.selections.length) throw new Error("Select at least one source file or folder");
    render(await request("prepare",{...f,authorized:true}));
  });
  $("pause").onclick=()=>handle(async()=>render(await request("pause")));
  $("resume").onclick=()=>handle(async()=>render(await request("resume",{job:state.job,authorized:true})));
  $("resolve").onclick=()=>handle(async()=>{
    const detail=state.result?.status;
    if (!detail?.decision_key || !$("choice").value) throw new Error("Select the current historical relationship");
    if (confirm("Record this relationship only if you know it is correct. Resume preparation?"))
      render(await request("resolve",{job:state.job,key:detail.decision_key,choice:$("choice").value,authorized:true}));
  });
  $("publish").onclick=()=>handle(async()=>{
    const p=state.result?.preview;
    if (p?.approval && confirm("Publish saved job "+state.job+" ("+p.selected_files+" files; history mode "+(p.history_mode||"native")+") from "+p.source+" @ "+p.source_branch+" / "+(p.source_base||"root")+" to "+p.destination+" @ "+p.destination_branch+" / "+(p.destination_base||"root")+"? Confirm the exact preview, paths, history exceptions and destination collaborator access. Source remains untouched."))
      render(await request("publish",{job:state.job,approval:p.approval,authorized:true}));
  });
  $("finalize").onclick=()=>handle(async()=>{
    const p=state.result?.preview;
    if (p?.approval && confirm("Confirm the selected history mode and its verified recovery bundles. For native mode, confirm ordinary GitHub History and supplementary access. Apply the separately reviewed source disposition: "+p.source_disposition+"?"))
      render(await request("finalize",{job:state.job,approval:p.approval,authorized:true,history_confirmed:true}));
  });
  async function jobs(offset) {
    const page=await request("jobs",{offset});
    $("job-list").replaceChildren(...page.rows.map(v=>new Option(v,v)));
    jobOffset=page.next_offset; $("jobs-next").disabled=!jobOffset;
  }
  $("jobs").onclick=()=>handle(()=>jobs(0));
  $("jobs-next").onclick=()=>handle(()=>jobs(jobOffset));
  $("inspect").onclick=()=>handle(async()=>{
    const job=value("job-id") || $("job-list").value;
    render(await request("inspect",{job}));
  });
  async function details(offset) {
    const field=$("detail-field").value;
    if (!field) return;
    const page=await request("details",{field,run:state.run,offset});
    text("detail-rows",page.rows);
    detailOffset=page.next_offset; $("detail-next").disabled=!detailOffset;
    if (field==="files") {
      $("browse-paths").replaceChildren(...page.rows.filter(v=>typeof v==="string").map(v=>new Option(v,v)));
      $("browse-use").disabled=!browseMatches();
    }
    if (field==="status.ambiguity.candidates") { choicePage=page.rows.filter(v=>typeof v==="string"); render(state); }
  }
  async function receipts(offset) {
    const page=await request("receipts",{offset});
    $("receipt-list").replaceChildren(...page.rows.map(v=>new Option(v,v)));
    receiptOffset=page.next_offset;
    $("receipts-next").disabled=!receiptOffset;
  }
  $("receipts").onclick=()=>handle(()=>receipts(0));
  $("receipts-next").onclick=()=>handle(()=>receipts(receiptOffset));
  $("receipt-download").onclick=()=>handle(async()=>{
    const run=$("receipt-list").value || (!state.active && state.run);
    if (!run) throw new Error("Select a completed operation receipt");
    const response=await fetch("/api/github-receipt",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({run})});
    if (!response.ok) throw new Error((await response.text()).trim());
    const url=URL.createObjectURL(await response.blob());
    const a=document.createElement("a");
    a.href=url; a.download="Migration Receipt "+run+".json";
    document.body.appendChild(a); a.click(); a.remove();
    setTimeout(()=>URL.revokeObjectURL(url),1000);
  });
  $("details").onclick=()=>handle(()=>details(0));
  $("detail-next").onclick=()=>handle(()=>details(detailOffset));
  $("detail-field").onchange=()=>{detailOffset=0; $("detail-next").disabled=true; text("detail-rows","");};
  $("browse-use").onclick=()=>{
    if (!browseMatches()) { text("error","Source selection changed; browse again before adding paths."); return; }
    const chosen=Array.from($("browse-paths").selectedOptions).map(o=>o.value);
    $("selection").value=Array.from(new Set([...fields().selections,...chosen])).join("\n");
  };
})();
