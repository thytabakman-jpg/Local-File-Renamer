"use strict";

const { test } = require("node:test");
const assert = require("node:assert/strict");
const { readFileSync } = require("node:fs");
const { runInNewContext } = require("node:vm");

test("operation review ignores a superseded error after revisiting the same run", async () => {
  const nodes = new Map();
  const el = id => {
    if (!nodes.has(id)) nodes.set(id, { replaceChildren() {} });
    return nodes.get(id);
  };
  const requests = [];
  const context = {
    el, show: (id, visible) => { el(id).visible = visible; },
    AbortController, URLSearchParams, setTimeout, clearTimeout,
    document: { querySelectorAll: () => [] },
    phases: {}, operationNames: {}, latest: {},
    fetch: (_url, {signal}) => new Promise(resolve => requests.push({resolve, signal}))
  };
  runInNewContext(readFileSync(new URL("../../app/ui/operations.js", `file://${__filename}`), "utf8"), context);
  const review = job => {
    context.latest = { Job: job, Revision: 1, Phase: "complete", Operation: "move" };
    return context.updateOperationReview(context.latest);
  };
  const stale = review("A");
  const other = review("B");
  const current = review("A");
  assert.equal(requests[0].signal.aborted, true);
  assert.equal(requests[1].signal.aborted, true);
  assert.equal(requests[2].signal.aborted, false);
  requests[0].resolve({ ok: false, text: async () => "superseded request failed" });
  await stale;
  assert.equal(el("operation-status").textContent, "Loading scan results…");
  assert.equal(el("retry-operation-results").visible, false);
  requests[1].resolve({ ok: false, text: async () => "other run failed" });
  await other;
  assert.equal(el("operation-status").textContent, "Loading scan results…");
  requests[2].resolve({ ok: false, text: async () => "current request failed" });
  await current;
  assert.match(el("operation-status").textContent, /current request failed/);
  assert.equal(el("retry-operation-results").visible, true);
});

test("reopening kept locations ignores a previous pagination reply", async () => {
  const nodes = new Map();
  const el = id => {
    if (!nodes.has(id)) {
      nodes.set(id, { open: true, replaceChildren(...children) { this.children = children; } });
    }
    return nodes.get(id);
  };
  const requests = [];
  const state = { Job: "move-run", Revision: 1, Phase: "complete", Operation: "move" };
  const context = {
    el, show: (id, visible) => { el(id).visible = visible; },
    AbortController, URLSearchParams, setTimeout, clearTimeout,
    document: { querySelectorAll: () => [], createElement: () => ({}) },
    phases: {}, operationNames: {}, latest: state,
    leaf: path => path, parentFolder: () => "/",
    fetch: (url, options) => new Promise(resolve => requests.push({ url, resolve, signal: options.signal }))
  };
  runInNewContext(readFileSync(new URL("../../app/ui/operations.js", `file://${__filename}`), "utf8"), context);
  const stale = context.loadKeptLocations(state, 100);
  const current = context.loadKeptLocations(state, 0);
  const reply = (path, next) => ({ ok: true, json: async () => ({
    Rows: [{ Path: path, Reason: "Kept" }], Total: 101, NextOffset: next
  }) });
  requests[1].resolve(reply("new-first-page", 100));
  await current;
  requests[0].resolve(reply("stale-second-page", 0));
  await stale;
  assert.equal(el("kept-location-status").textContent, "1–1 of 101");
  assert.match(el("kept-location-rows").children[0].textContent, /new-first-page/);
  assert.equal(el("kept-location-next").visible, true);
  assert.equal(requests[0].signal?.aborted, true);
});

test("GitHub migration retains action failures and forbids replay of terminal source disposition", async () => {
  const nodes = new Map(), requests = [];
  const el = id => {
    if (!nodes.has(id)) nodes.set(id, {value:"", options:[], selectedOptions:[], disabled:false,
      replaceChildren(...children) { this.options=children; this.value=children[0]?.value || ""; }});
    return nodes.get(id);
  };
  const context = {document:{getElementById:el},window:{},setInterval:()=>0,
    Option:function(label,value){this.label=label;this.value=value;},confirm:()=>true,
    fetch:async (_url,{body}) => {
      const cmd=JSON.parse(body); requests.push(cmd.action);
      if(cmd.action==="publish") return {ok:false,text:async()=>"Source refs changed; no write"};
      return {ok:true,json:async()=>context.response};
    }};
  const ready={engine_ready:true,python_found:true,git_found:true,gh_found:true,active:false,job:"a",run:"r",
    result:{preview:{approval:"token",selected_files:1,source:"owner/source",destination:"owner/dest",source_branch:"main",destination_branch:"main"},status:{phase:"READY"}},detail_fields:{}};
  context.response=ready;
  runInNewContext(readFileSync(new URL("../../app/ui/github.js", `file://${__filename}`),"utf8"),context);
  await context.window.refreshGitHubMigration();
  assert.equal(el("gm-publish").disabled,false);
  await el("gm-publish").onclick();
  assert.match(el("gm-error").textContent,/Source refs changed/);
  await context.window.refreshGitHubMigration();
  assert.match(el("gm-error").textContent,/Source refs changed/);
  for (const phase of ["SOURCE_WRITE_PENDING","SOURCE_RECONCILIATION_REQUIRED","COMPLETE_MOVE","COMPLETE_COPY"]) {
    context.response={...ready,result:{...ready.result,status:{phase}}};
    await context.window.refreshGitHubMigration();
    assert.equal(el("gm-publish").disabled,true,phase);
    if(phase.startsWith("COMPLETE")) assert.equal(el("gm-finalize").disabled,true,phase);
  }
});
