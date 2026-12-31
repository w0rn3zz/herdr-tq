import assert from "node:assert/strict";
import { readFileSync } from "node:fs";

let language = "en";
function props() { return { language }; }
const now = Date.parse("2026-12-31T14:00:00Z");
const data = demo(now, 1);
const week = demo(now, 7);
assert.deepEqual(week.codex, data.codex);
assert.deepEqual(week.limits, data.limits);
assert.ok(week.opencode.from < data.opencode.from);
assert.notDeepEqual(week.opencode.rows, data.opencode.rows);
assert.equal(amount(null), "—");
assert.equal(amount(0), "0");
assert.equal(status({ loading: true }, now, 1).label, "Loading…");
assert.equal(status({}, now, 1).label, "No data");
assert.equal(status({ checked: now - 120000 }, now, 1).fresh, false);
assert.equal(status({ checked: now }, now, 1, now).fresh, false);
assert.equal(status({ checked: now, error: true }, now, 1).fresh, false);
assert.equal(summarize({}, now).next, undefined);
assert.deepEqual(summarize({ codex: { error: true } }, now).warnings, ["Error"]);
const summary = summarize(data, now);
assert.equal(summary.next.left, 18);
assert.equal(summary.next.hours, 168);
assert.deepEqual(summary.warnings, ["Exhausted windows"]);
assert.ok(summarize({ ...data, codex: { error: true } }, now).warnings.includes("Partial"));
const [first, second] = data.limits.rows;
first.reset = now;
assert.equal(summarize(data, now).next.left, 0);
first.reset = second.reset;
assert.equal(summarize(data, now).next.left, 0);
second.left = null;
assert.equal(summarize(data, now).next.left, 18);
first.reset = null;
assert.doesNotMatch(summarize(data, now).hint, /%/);
data.limits.error = true;
assert.equal(summarize(data, now).next, undefined);
language = "ru";
for (const [, key] of readFileSync("tq-usage/main.js", "utf8").matchAll(/\btr\("([^"]+)"/g)) {
  assert.ok(RU[key], key);
}
assert.equal(status({}, now, 1).label, RU["No data"]);

language = "en";
const usage = new Usage();
let completed, updated;
function setShared(key, time) {
  assert.equal(key, refreshed);
  updated = time;
}
const cx = { notify() {}, timer: { after(_, done) { assert.equal(completed, undefined); completed = done; } } };
usage.refresh(cx);
usage.refresh(cx);
assert.equal(usage.loading, true);
completed(cx);
assert.equal(usage.loading, false);
assert.ok(updated > 0);
