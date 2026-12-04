"use strict";
const el = id => document.getElementById(id);
let latest = {}, closed = false, closing = false;
let requests = [], actions = [], notes = [], resets = 0;
const notice = message => notes.push(message);
const resetScanOptions = () => { resets++; };
const render = () => syncProfileControls();
window.fetch = url => new Promise(resolve => requests.push({url, resolve}));
let actionResolve;
const action = (name, fields) => new Promise(resolve => { actions.push({name, fields}); actionResolve = resolve; });
const assert = (condition, message) => { if (!condition) throw Error(message); };
const tick = () => new Promise(resolve => setTimeout(resolve, 0));
async function until(condition) {
  for (let i = 0; i < 50; i++) { if (condition()) return; await tick(); }
  throw Error("Expected asynchronous transition did not occur");
}
function data(name, revision, active = "A") {
  const values = {scope:{}, naming:{prefer_specific_title: name === "B"}, evidence:{},
    ai:{model:"off", invoke:"never"}, resources:{}, recovery:{}, cache:{}, execution:{}};
  return {profiles:["A","B","C"], active, revision, defaults:values, effective:structuredClone(values),
    fields:{"naming.prefer_specific_title":{label:"Prefer title"},"ai.model":{label:"Model"},"ai.invoke":{label:"Invocation"}}};
}
function respond(index, profile, revision, active = "A") {
  requests[index].resolve({ok:true, json:async () => data(profile, revision, active)});
}
function choose(name) {
  el("profiles").value = name;
  el("profiles").dispatchEvent(new Event("change"));
}
async function runSettingsTests() {
  bindSettingsControls();
  const boot = loadSettings("", true);
  respond(0, "A", 1);
  await boot;
  assert(resets === 1 && scanProfile.active === "A" && !el("save-profile").disabled, "initial active profile not loaded");
  choose("B");
  choose("C");
  assert(el("save-profile").disabled && el("restore-profile").disabled, "writes enabled during load");
  el("save-profile").click();
  assert(actions.length === 0, "stale profile was saved");
  respond(1, "B", 2);
  await until(() => requests.length === 3);
  assert(new URLSearchParams(requests[2].url.split("?")[1]).get("profile") === "C", "newest selection discarded");
  respond(2, "C", 3);
  await until(() => !profileLoading);
  assert(el("profile-name").value === "C" && profiles.revision === 3 && scanProfile.active === "A", "stale profile displayed or active scan changed");
  choose("B");
  requests[3].resolve({ok:false, text:async () => "load failed"});
  await until(() => !profileLoading);
  assert(el("profiles").value === "C" && profiles.revision === 3 && notes.includes("load failed"), "failed load did not restore coherent profile");
  el("profile-name").value = "B";
  el("save-profile").click();
  assert(actions.length === 1 && actions[0].fields.revision === 3 && actions[0].fields.profile === "B", "save payload stale");
  assert(el("profiles").disabled && el("save-profile").disabled, "profile write not isolated");
  actionResolve({ok:true});
  await until(() => requests.length === 5);
  respond(4, "B", 4, "B");
  await until(() => !profileLoading && !profileWritePending);
  assert(scanProfile.active === "B" && profiles.revision === 4 && !el("save-profile").disabled, "save failed to refresh active defaults");
  el("restore-profile").click();
  assert(actions.length === 2 && actions[1].fields.profile === "B" && actions[1].fields.revision === 4, "restore used wrong loaded identity");
  actionResolve({ok:true});
  await until(() => requests.length === 6);
  respond(5, "B", 5, "B");
  await until(() => !profileLoading && !profileWritePending);
  latest.Busy = true;
  syncProfileControls();
  assert(el("save-profile").disabled && el("restore-profile").disabled, "busy app permits profile writes");
  el("result").textContent = "PASS: settings interactions";
}
