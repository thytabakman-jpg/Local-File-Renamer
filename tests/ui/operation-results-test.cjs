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
