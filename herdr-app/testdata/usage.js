import assert from "node:assert/strict";
import { readFileSync } from "node:fs";

let language = "en";
function props() { return { language }; }
const now = Date.parse("2026-12-31T14:00:00Z");
const data = { limits: { checked: now, rows: [
  { name: "Codex", minutes: 10080, left: 18, reset: now + 2400000 },
  { name: "Codex", minutes: 300, left: 0, reset: now + 7200000 },
] } };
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
assert.equal(summary.next.minutes, 10080);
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
const iso = ms => new Date(ms).toISOString();
const limitsResult = {
  checked_at: iso(now), metrics: [
    { group: "codex", period: { window_minutes: 300 }, value: 12, reset_at: iso(now + 60000) },
    { group: "codex", period: { window_minutes: 10080 }, value: 0, reset_at: iso(now + 1800000) },
  ],
};
const tokensResult = { checked_at: iso(now), metrics: [
  { period: { date: "2026-12-29" }, value: 12 }, { period: { date: "2026-12-31" }, value: 0 },
] };
const local = { checked_at: iso(now), partial: true, period: { from: iso(now - 1000), to: iso(now) }, metrics: [
  { provider: "openai", category: "cache_read", unconfirmed_zero: true, value: 0 },
  { provider: "openai", category: "input", value: 12 },
  { provider: "openai", category: "output" },
] };
const report = { account_since: iso(now - 1), limits: [limitsResult], usage: [tokensResult] };
const state = {};
finish(state, ["limits", "codex"], report, now);
finish(state, ["today"], { usage: [local] }, now);
assert.equal(state.today.unconfirmed, true);
assert.equal(state.today.missing, true);
assert.equal(state.today.rows[0][4], null);
assert.equal(state.today.rows[0][1], 12);
assert.equal(state.today.from, now - 1000);
assert.deepEqual(state.codex.rows, [["2026-12-31", 0], ["2026-12-29", 12]]);
assert.equal(summarize(state, now).next.left, 12);
assert.equal(summarize(state, now + 60000).next.left, 0);
assert.equal(summarize(state, now + 600000).next, undefined);
assert.equal(due("limits", state.limits, now + 59999), false);
assert.equal(due("limits", state.limits, now + 60000), true);
finish(state, ["limits"], report, now + 60000);
assert.equal(due("limits", state.limits, now + 61000), false);
finish(state, ["codex"], { account_since: report.account_since, usage: [{ error: "auth" }] }, now + 61000);
assert.equal(summarize(state, now + 61000).next.left, 0);
assert.equal(state.codex.checked, now);
assert.equal(status(state.codex, now + 61000, 15).stale, true);
assert.equal(state.codex.rows[0][1], 0);
finish(state, ["limits"], { limits: [{ error: "rate_limited", retry_at: iso(now + 900000) }] }, now + 62000);
assert.equal(due("limits", state.limits, now + 500000, true), false);
assert.equal(summarize(state, now + 62000).next, undefined);
finish(state, ["limits"], { ...report, account_since: iso(now + 1000000) }, now + 1000000);
assert.equal(state.codex, undefined);
assert.equal(state.today.rows[0][1], 12);
finish(state, ["codex"], { usage: [{ error: "auth" }] }, now + 1000001);
assert.equal(state.limits, undefined);
assert.equal(state.codex.rows, undefined);

const values = new Map(), calls = [], pending = [];
function shared(key) { return values.get(key); }
function setShared(key, value) { values.set(key, structuredClone(value)); }
function home() { return "/home"; }
async function readTextFile() { return "/bin/tq\n"; }
async function exec(bin, args) {
  assert.equal(bin, "/bin/tq");
  assert.equal(args[0], "board-usage");
  const source = args[1];
  calls.push(source);
  const result = ["today", "week"].includes(source) ? { usage: [local] } : {
    ...report, limits: [{ ...limitsResult, metrics: [] }],
  };
  return { code: 0, stdout: JSON.stringify(result) };
}
let clock = now;
Date.now = () => clock;
const sidebar = new Usage();
sidebar.state = {};
const cx = { notify() {}, spawn(fn) { pending.push(fn(cx)); } };
async function tick(minutes, expected) {
  clock = now + minutes * 60000;
  sidebar.tick(cx);
  sidebar.tick(cx);
  await Promise.all(pending.splice(0));
  assert.deepEqual(calls.splice(0), expected);
}
await tick(0, ["limits"]);
await tick(4, []);
await tick(5, ["limits"]);
sidebar.select(1);
await tick(5, ["codex", "today"]);
await tick(6, ["today"]);
sidebar.select(7);
await tick(6, ["week"]);
await tick(10, ["limits", "week"]);
await tick(15, ["limits", "week"]);
await tick(20, ["both", "week"]);
sidebar.select(7, true);
await tick(20, ["both", "week"]);
setShared(panel, null);
await tick(35, ["limits"]);
