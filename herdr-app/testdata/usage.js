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
assert.deepEqual(summarize({ limits: { error: true } }, now).warnings, ["Error"]);
const summary = summarize(data, now);
assert.equal(summary.next.left, 18);
assert.equal(summary.featured.left, 0);
assert.equal(summary.featured.minutes, 300);
assert.equal(summarize({ limits: { checked: now, rows: [
  { ...data.limits.rows[0], left: null, reset: now + 1 }, data.limits.rows[0],
] } }, now).next.left, 18);
assert.equal(summary.next.minutes, 10080);
assert.deepEqual(summary.warnings, ["Exhausted windows"]);
assert.ok(summarize({ limits: { ...data.limits, partial: true } }, now).warnings.includes("Partial"));
const [first, second] = data.limits.rows;
first.reset = now;
assert.equal(summarize(data, now).next.left, 0);
first.reset = second.reset;
assert.equal(summarize(data, now).next.left, 0);
second.left = null;
assert.equal(summarize(data, now).next.left, 18);
first.reset = null;
assert.equal(summarize(data, now).next, undefined);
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
assert.equal(state.today.rows[0][1].cache_read.unconfirmed, true);
assert.equal(state.today.rows[0][1].output.value, undefined);
assert.equal(state.today.rows[0][1].input.value, 12);
assert.equal(state.today.from, now - 1000);
assert.deepEqual(state.codex.rows.map(([date, reading]) => [date, reading.value]), [["2026-12-31", 0], ["2026-12-29", 12]]);
assert.equal(summarize(state, now).next.left, 12);
assert.equal(summarize(state, now + 60000).next.left, 0);
assert.equal(summarize(state, now + 600000).next, undefined);
assert.equal(due("limits", state, now + 59999), false);
assert.equal(due("limits", state, now + 60000), true);
finish(state, ["limits"], report, now + 60000);
assert.equal(due("limits", state, now + 61000), false);
finish(state, ["codex"], { account_since: report.account_since, usage: [{ error: "auth" }] }, now + 61000);
assert.equal(summarize(state, now + 61000).next.left, 0);
assert.equal(state.codex.checked, now);
assert.equal(status(state.codex, now + 61000, 15).stale, true);
assert.equal(state.codex.rows[0][1].value, 0);
finish(state, ["limits"], { limits: [{ error: "rate_limited", retry_at: iso(now + 900000) }] }, now + 62000);
assert.equal(due("limits", state, now + 500000, true), false);
assert.equal(summarize(state, now + 62000).next, undefined);
finish(state, ["limits"], { ...report, account_since: iso(now + 1000000) }, now + 1000000);
assert.equal(state.codex, undefined);
assert.equal(state.today.rows[0][1].input.value, 12);
finish(state, ["codex"], { usage: [{ error: "auth" }] }, now + 1000001);
assert.equal(state.limits.rows, undefined);
assert.equal(state.codex.rows, undefined);

for (const key of ["limits", "codex"]) {
  const blocked = {};
  const until = now + 1200000;
  finish(blocked, ["limits", "codex"], report, now);
  const failure = { error: "rate_limited", retry_at: iso(until) };
  finish(blocked, [key], { account_since: report.account_since, limits: [failure], usage: [failure] }, now);
  finish(blocked, [], undefined, now + 2000, true);
  assert.equal(blocked[key].rows, undefined);
  const same = structuredClone(blocked);
  finish(same, [], { account_since: report.account_since }, now + 5000, true);
  assert.equal(due(key, same, now + 5000), false);
  assert.equal(due(key, same, until - 1, true), false);
  assert.equal(due(key, same, until), true);
  assert.equal(due(key === "limits" ? "codex" : "limits", same, now + 5000), true);
  finish(blocked, [], { account_since: iso(now + 5000) }, now + 5000, true);
  assert.equal(due(key, blocked, now + 5000), true);
}

for (const key of ["limits", "codex"]) {
  const unverified = {};
  finish(unverified, ["limits", "codex"], report, now);
  const until = now + 1200000;
  const failure = { error: "rate_limited", retry_at: iso(until) };
  finish(unverified, ["limits", "codex"], {
    limits: [key === "limits" ? failure : limitsResult],
    usage: [key === "codex" ? failure : tokensResult],
  }, now, true);
  assert.equal(unverified.limits.rows, undefined);
  assert.equal(unverified.codex.rows, undefined);
  assert.equal(due(key, unverified, now + 1000, true), false);
  assert.equal(due(key, unverified, now + 300000), false);
  finish(unverified, [], { account_since: report.account_since }, now + 301000, true);
  assert.equal(due(key, unverified, until - 1), false);
  assert.equal(due(key, unverified, until), true);
}

const values = new Map(), calls = [], pending = [];
function shared(key) { return values.get(key); }
function setShared(key, value) { values.set(key, structuredClone(value)); }
function home() { return "/home"; }
async function readTextFile() { return "/bin/tq\n"; }
let owner = report.account_since;
let limitsOverride;
async function exec(bin, args) {
  assert.equal(bin, "/bin/tq");
  assert.equal(args[0], "board-usage");
  const source = args[1];
  if (source === "agents") return { code: 0, stdout: JSON.stringify(configured) };
  calls.push(source);
  if (source === "limits" && limitsOverride) return { code: 0, stdout: JSON.stringify(limitsOverride) };
  if (source === "owner") {
    return { code: 0, stdout: JSON.stringify({ account_since: owner, limits: [], usage: [] }) };
  }
  const result = ["today", "week"].includes(source) ? { limits: [], usage: [local] } : {
    ...report, account_since: owner,
    limits: [{ checked_at: iso(clock), metrics: [{ ...limitsResult.metrics[0], reset_at: iso(clock + 3600000) }] }],
    usage: [{ ...tokensResult, checked_at: iso(clock) }],
  };
  return { code: 0, stdout: JSON.stringify(result) };
}
let clock = now;
Date.now = () => clock;
let configured = ["codex", "opencode", "claude"];
const sidebar = new Usage();
sidebar.agents = [];
sidebar.actions = [];
sidebar.configure(configured);
sidebar.detailScroll = sidebar.scroll = { scroll_to_item() {} };
const cx = { notify() {}, stop_propagation() {}, spawn(fn) { pending.push(fn(cx)); } };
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
sidebar.toggle(true, cx);
assert.equal(sidebar.visibleData().limits.rows, undefined);
await tick(5, ["owner"]);
assert.equal(sidebar.visibleData().limits.rows[0].left, 12);
sidebar.details = true;
await tick(5, ["codex"]);
sidebar.agent = "opencode";
await tick(6, ["today"]);
sidebar.days = 7;
assert.equal(sidebar.visibleData().opencode.rows, undefined);
await tick(6, ["week"]);
await tick(10, ["limits", "week"]);
await tick(15, ["limits", "week"]);
await tick(20, ["limits", "week"]);
sidebar.pending = "week";
await tick(20, ["week"]);
sidebar.back();
assert.equal(sidebar.cursor, "usage-link");
sidebar.toggle(false, cx);
await tick(25, ["limits"]);

clock += 12000;
owner = iso(clock);
sidebar.toggle(true, cx);
assert.ok(sidebar.state.codex.rows.length);
assert.equal(sidebar.visibleData().codex.rows, undefined);
assert.equal(sidebar.visibleData().limits.rows, undefined);
await tick(25.2, ["owner"]);
assert.equal(sidebar.state.codex, undefined);
assert.equal(sidebar.state.limits, undefined);
assert.ok(sidebar.state.today.rows.length);
sidebar.details = true;
await tick(25.2, ["both"]);
assert.equal(sidebar.state.account, owner);
sidebar.toggle(false, cx);
clock += 5 * 60000;
sidebar.tick(cx);
assert.ok(sidebar.state.limits.loading);
sidebar.toggle(true, cx);
await tick(30.2, ["limits"]);
assert.equal(sidebar.visibleData().codex.rows, undefined);
await tick(30.2, ["owner"]);
assert.ok(sidebar.visibleData().codex.rows.length);

sidebar.toggle(false, cx);
clock += 12000;
owner = undefined;
sidebar.toggle(true, cx);
await tick(30.4, ["owner"]);
assert.equal(sidebar.visibleData().codex.error, "read");
assert.equal(sidebar.visibleData().codex.rows, undefined);
assert.equal(sidebar.visibleData().limits.rows, undefined);
assert.ok(sidebar.visibleData().opencode.rows.length);
await tick(30.4, []);

owner = iso(clock);
sidebar.pending = "limits";
await tick(30.4, ["limits"]);
sidebar.details = true;
await tick(30.4, ["codex"]);
assert.ok(sidebar.visibleData().codex.rows.length);
assert.ok(summarize(sidebar.visibleData(), clock).next);
const retryAt = clock + 25 * 60000;
limitsOverride = {
  account_invalidated: true, usage: [],
  limits: [{ error: "rate_limited", retry_at: iso(retryAt), metrics: [] }],
};
await tick(35.4, ["limits"]);
const afterLogout = sidebar.visibleData();
assert.equal(sidebar.state.account, undefined);
assert.equal(afterLogout.limits.rows, undefined);
assert.equal(summarize(afterLogout, clock).next, undefined);
assert.equal(afterLogout.codex.rows, undefined);
assert.equal(afterLogout.codex.checked, undefined);
assert.ok(afterLogout.opencode.rows.length);
assert.equal(due("limits", sidebar.state, retryAt - 1, true), false);
assert.equal(due("limits", sidebar.state, retryAt), true);

sidebar.back();
sidebar.pin("claude");
assert.equal(shared(pinnedKey), "claude");
sidebar.toggle(false, cx);
sidebar.toggle(true, cx);
assert.equal(sidebar.agent, "claude");
sidebar.details = true;
sidebar.agent = "opencode";
assert.equal(sidebar.primary, "claude");
sidebar.key({ key: "escape" }, cx);
assert.equal(sidebar.details, false);
await tick(35.4, ["owner"]);
configured = ["claude"];
sidebar.configure(configured);
assert.equal(sidebar.primary, "claude");
assert.equal(sidebar.state.limits, undefined);
await tick(60, []);
sidebar.configure(["codex"]);
assert.equal(sidebar.primary, "codex");
sidebar.tick(cx);
sidebar.configure([]);
await tick(61, ["limits"]);
assert.deepEqual(sidebar.state, {});
sidebar.configure(undefined);
assert.equal(sidebar.configError, true);
const duplicate = {};
finish(duplicate, ["codex"], { ...report, usage: [{ ...tokensResult, metrics: [
  ...tokensResult.metrics, { period: { date: "2026-12-31" }, value: 123, stale: true },
] }] }, now);
assert.equal(duplicate.codex.rows.length, 2);
assert.equal(duplicate.codex.rows[0][1].value, 123);
assert.equal(duplicate.codex.rows[0][1].stale, true);

const window = { viewport_size: () => ({ width: 280, height: 480 }) };
function settings() { return { zoom: 1 }; }
function theme() { return {}; }
const Popover = { new: div };
const h_flex = div, v_flex = div;
const rendered = [];
function div() {
  const element = new Proxy({}, {
    get: (_, method) => (...args) => {
      if (method === "when" && args[0]) args[1](element);
      if (method === "child" && typeof args[0] === "string") rendered.push(args[0]);
      return element;
    },
  });
  return element;
}
sidebar.width = 160;
sidebar.configure(["codex", "opencode", "claude"]);
sidebar.open = true;
sidebar.agent = sidebar.primary;
sidebar.state = { checkedOpening: sidebar.opening };
finish(sidebar.state, ["limits", "codex"], report, now);
finish(sidebar.state, ["today"], { usage: [local] }, now);
clock = now;
function activate(id) {
  rendered.length = 0;
  sidebar.render();
  const action = sidebar.actions.find(a => a.id === id);
  assert.ok(action, id);
  action.run();
}
activate("pin-codex");
assert.ok(rendered.includes("Exhausted · 0%"));
assert.ok(rendered.includes("Source not connected"));
activate("usage-link");
activate("choose");
activate("agent-opencode");
activate("source");
assert.ok(rendered.includes("Zero unconfirmed"));
assert.ok(rendered.includes("No data"));
activate("days-7");
assert.ok(rendered.includes("OpenCode may report missing counts as zero."));
assert.equal(sidebar.active, "week");
activate("choose");
activate("agent-claude");
assert.ok(!rendered.includes("Zero unconfirmed"));
activate("back");
assert.equal(sidebar.primary, "codex");
activate("pin-claude");
assert.equal(sidebar.primary, "claude");
activate("usage-link");
assert.equal(sidebar.agent, "claude");
activate("source");
assert.equal(sidebar.actions.some(a => a.id === "refresh"), false);

for (const response of [undefined, { limits: [{ error: "timeout" }] }, { usage: [tokensResult] }]) {
  const snapshot = {};
  finish(snapshot, ["limits", "codex"], report, now);
  finish(snapshot, ["codex"], response, now + 1000);
  assert.equal(snapshot.limits?.rows, undefined);
  assert.equal(snapshot.codex.rows, undefined);
}
for (const metric of [null, {}, { period: { date: 42 } }]) {
  const snapshot = { codex: { loading: true } };
  finish(snapshot, ["codex"], { ...report, usage: [{ checked_at: iso(now), metrics: [metric] }] }, now);
  assert.equal(snapshot.codex.error, "invalid_data");
  assert.equal(due("codex", snapshot, now, true), true);
}
const unknownWindow = {};
finish(unknownWindow, ["limits"], { ...report, limits: [{ checked_at: iso(now), metrics: [{ value: 42 }] }] }, now);
assert.equal(unknownWindow.limits.rows[0].minutes, undefined);

sidebar.width = 268;
window.viewport_size = () => ({ width: 900, height: 600 });
sidebar.render();
sidebar.cursor = "source";
sidebar.key({ key: "left" }, cx);
assert.equal(sidebar.agent, "claude");
sidebar.cursor = "back";
sidebar.key({ key: "tab", modifiers: {} }, cx);
assert.equal(sidebar.cursor, "agent-claude");
sidebar.key({ key: "right" }, cx);
assert.equal(sidebar.agent, "codex");
assert.equal(sidebar.primary, "claude");
