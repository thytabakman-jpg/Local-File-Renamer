const {test} = require("node:test");
const assert = require("node:assert/strict");
const fs = require("node:fs");
const vm = require("node:vm");
const path = require("node:path");
const ctx = vm.createContext({AbortController, AbortSignal});
vm.runInContext(fs.readFileSync(path.join(__dirname, "../ui/requests.js"), "utf8"), ctx);
const {createRefreshQueue, createLatestRead} = ctx;
const tick = () => new Promise(resolve => setImmediate(resolve));

test("state refreshes never overlap and action refresh gets a trailing read", async () => {
  let active = 0, max = 0, reads = 0;
  const releases = [];
  const refresh = createRefreshQueue(async () => {
    max = Math.max(max, ++active);
    ++reads;
    await new Promise(resolve => releases.push(resolve));
    --active;
  }, () => false);
  const first = refresh();
  await tick();
  const action = refresh();
  assert.equal(refresh(), action);
  assert.equal(reads, 1);
  releases.shift()();
  await tick();
  assert.equal(reads, 2);
  releases.shift()();
  await Promise.all([first, action]);
  assert.equal(max, 1);
  assert.equal(reads, 2);
});

test("stopped poll does not perform a trailing read", async () => {
  let stop = false, count = 0, release;
  const refresh = createRefreshQueue(async () => {
    ++count;
    await new Promise(resolve => release = resolve);
  }, () => stop);
  const first = refresh();
  await tick();
  refresh();
  stop = true;
  release();
  await first;
  await refresh();
  assert.equal(count, 1);
});

test("superseded reads are aborted and cannot publish late results", () => {
  const reads = createLatestRead();
  const first = reads.begin();
  const second = reads.begin();
  assert.equal(first.signal.aborted, true);
  assert.equal(first.current(), false);
  assert.equal(second.current(), true);
  reads.cancel();
  assert.equal(second.signal.aborted, true);
  assert.equal(second.current(), false);
  const third = reads.begin();
  assert.equal(third.current(), true);
});

test("refresh queue can recover after a rejected read", async () => {
  let count = 0;
  const refresh = createRefreshQueue(async () => {
    if (++count === 1) throw new Error("failed");
  }, () => false);
  await assert.rejects(refresh(), /failed/);
  await refresh();
  assert.equal(count, 2);
});
