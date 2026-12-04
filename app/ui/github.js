// Single UI client of the same narrow controller exposed through MCP.
(() => {
  const $ = id => document.getElementById("gm-" + id);
  let state = {}, detailOffset = 0, jobOffset = 0, currentRun = "", waiting = false, choicePage = [];
  const text = (id,value) => { $(id).textContent = value == null ? "" : typeof value === "string" ? value : JSON.stringify(value,null,2); };
  async function request(action,fields={}) {
    const response = await fetch("/api/github-migration", {method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({action,...fields})});
    if (!response.ok) throw new Error((await response.text()).trim());
    return response.json();
  }
  async function handle(fn) {
    if (waiting) return;
    waiting = true;
    try { await fn(); } catch (error) { text("error",error.message); }
    finally { waiting=false; }
  }
  const value = name => $(name).value.trim();
  function fields() {
    return {source:value("source"),destination:value("destination"),source_branch:value("source-branch")||"main",destination_branch:value("destination-branch")||"main",source_base:value("source-base"),destination_base:value("destination-base"),selections:value("selection").split(/\r?\n/).map(s=>s.trim()).filter(Boolean),disposition:value("disposition"),allow_history_index:$("history-index").checked};
  }
  function browseMatches() {
    const f=fields(), r=state.result;
    return r?.browse_source===f.source && r?.browse_branch===f.source_branch && r?.browse_base===f.source_base;
  }
  function render(next) {
    state=next;
    const preview=next.result?.preview || null;
    text("requirements", "Engine: "+(next.engine_ready?"verified":"import v3 ZIP")+
      " · Python: "+(next.python_found?"found":"missing")+" · Git: "+(next.git_found?"found":"missing")+" · GitHub CLI: "+(next.gh_found?"found":"missing"));
    text("progress", [next.operation,next.active?"Running":"Idle",next.job,next.progress].filter(Boolean).join(" · "));
    text("error",next.error || "");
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
    $("publish").disabled ||= !preview?.approval || !next.job;
    $("finalize").disabled ||= !preview?.approval || !next.job || !["DESTINATION_VERIFIED_SOURCE_PENDING","COPY_VERIFIED_WEB_HISTORY_PENDING","SOURCE_WRITE_PENDING","SOURCE_RECONCILIATION_REQUIRED","COMPLETE_COPY","COMPLETE_MOVE"].includes(phase);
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
  window.refreshGitHubMigration = () => handle(refresh);
  setInterval(() => { if (!$("view").hidden && !waiting) handle(refresh); },1500);
  $("import").onclick=()=>handle(async()=>{
    const file=$("archive").files[0]; if (!file) throw new Error("Choose GitHub Migrator v3.zip");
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
    if (p?.approval && confirm("Publish the reviewed "+p.selected_files+" files and their history to "+p.destination+"? Confirm destination collaborator access. Source remains untouched."))
      render(await request("publish",{job:state.job,approval:p.approval,authorized:true}));
  });
  $("finalize").onclick=()=>handle(async()=>{
    const p=state.result?.preview;
    if (p?.approval && confirm("Confirm you inspected GitHub History and the supplementary history record and can access every required version. Apply the separately reviewed source disposition: "+p.source_disposition+"?"))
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
    const job=$("job-list").value || value("job-id");
    render(await request("inspect",{job}));
  });
  async function details(offset) {
    const field=$("detail-field").value;
    if (!field) return;
    const page=await request("details",{field,run:state.run,offset});
    text("detail-rows",page.rows);
    detailOffset=page.next_offset; $("detail-next").disabled=!detailOffset;
    if (field==="files") {
      $("browse-paths").replaceChildren(...page.rows.map(v=>new Option(v,v)));
      $("browse-use").disabled=!browseMatches();
    }
    if (field==="status.ambiguity.candidates") { choicePage=page.rows; render(state); }
  }
  $("details").onclick=()=>handle(()=>details(0));
  $("detail-next").onclick=()=>handle(()=>details(detailOffset));
  $("detail-field").onchange=()=>{detailOffset=0; $("detail-next").disabled=true; text("detail-rows","");};
  $("browse-use").onclick=()=>{
    if (!browseMatches()) { text("error","Source selection changed; browse again before adding paths."); return; }
    const chosen=Array.from($("browse-paths").selectedOptions).map(o=>o.value);
    $("selection").value=Array.from(new Set([...fields().selections,...chosen])).join("\n");
  };
})();
