import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { runInNewContext } from "node:vm";

// Load just the board class without the native Herdr modules.
const source = readFileSync(new URL("../herdr-app/tq-board/main.js", import.meta.url), "utf8");
const Board = runInNewContext("(" + source.split("export default ")[1] + ")", { View: class {} });

test("project and status filters compose in both views without hiding orphaned tasks in All", () => {
  const b = new Board();
  b.board = { projects: [{key:"alpha"}, {key:"beta"}], tasks: [
    { project: "alpha", key: "a", labels: { stale: true } },
    { project: "alpha", key: "b", labels: {} },
    { project: "beta", key: "c", labels: { stale: true } },
  ] };
  for (const view of ["tasks", "lanes"]) {
    b.view = view;
    b.project = "alpha";
    b.filter = "stale";
    assert.equal(b.tasks().length, 1);
    assert.equal(b.tasks()[0].key, "a");
    assert.equal(b.projectTasks().length, 2);
    b.project = "removed";
    assert.equal(b.tasks().length, 2);
    b.filter = null;
    assert.equal(b.tasks().length, 3);
  }
});

test("N leaves the board alone and P still opens the project filter", () => {
  const b = new Board();
  b.board = {};
  b.handle = { is_focused: () => true };
  const calls = [];
  b.openPicker = (_, mode) => calls.push(mode);
  b.onKey({keystroke: "n"}, {});
  b.onKey({keystroke: "p"}, {});
  assert.deepEqual(calls, ["filter"]);
});

test("No project shows only loose tasks", () => {
  const b = new Board();
  b.board = { projects: [{ key: "one" }], tasks: [{ key: "a" }, { key: "b", project: "one" }] };
  b.project = "*";
  assert.equal(b.projectTasks().length, 1);
  assert.equal(b.projectTasks()[0].key, "a");
});

test("the project editor saves a folder with the name and supports clearing it", () => {
  const b = new Board();
  const calls = [];
  b.changeProject = (_, args) => calls.push([...args]);
  b.projectPrefix = { value: () => "MCP" };
  b.projectTitle = { value: () => "Demo" };
  b.projectFolder = { value: () => "/src/demo" };
  b.picker = { edit: {} };
  b.saveProject();
  b.picker.edit = { key: "demo", path: "/src/demo" };
  b.projectFolder = { value: () => "" };
  b.saveProject();
  assert.deepEqual(calls, [
    ["init", "--prefix", "MCP", "--name", "Demo", "--", "/src/demo"],
    ["rename", "demo", "--clear", "--prefix", "MCP", "--", "Demo"],
  ]);
});

test("checklist progress replaces repeated items but keeps open subtasks and PRs", () => {
  const b = new Board();
  const task = {
    labels: { total: 2, done: 1, remaining: ["api: Dev", "item: test", "PR #4"] },
    checklist: [{ text: "test" }, { done: true }, { promoted_to: "api" }],
  };
  const summary = b.taskSummary(task);
  assert.deepEqual(summary.rest, ["api: Dev", "PR #4"]);
  assert.equal(summary.progress, "1/2");
  assert.equal(task.labels.remaining.length, 3);
  assert.deepEqual(b.taskSummary({
    labels: { total: 0, done: 0, remaining: ["item: test"] }, checklist: [{}],
  }).rest, []);
});

test("descriptions stay with the selected local task and omit the repeated title", async () => {
  const reads = [];
  const BoardWithFiles = runInNewContext("(" + source.split("export default ")[1] + ")", {
    View: class {}, readTextFile: async (path) => {
      reads.push(path);
      return "# Example\n\n## Context\nText";
    },
  });
  const b = new BoardWithFiles();
  b.board = { tasks: [{key:"a", title:"Example", dir:"/local"}, {key:"b", ticket:"EX-2", dir:"/remote"}] };
  let pending;
  const cx = { spawn(fn) { pending = fn(cx); }, notify() {} };
  b.select(cx, {key:"a"});
  await pending;
  assert.equal(b.description, "## Context\nText");
  b.select(cx, {key:"a"});
  b.select(cx, {key:"b"});
  await pending;
  assert.equal(b.description, "");
  assert.deepEqual(reads, ["/local/DESCRIPTION.md", "/local/DESCRIPTION.md"]);
});

test("both tabs keep the project picker without a new task button", () => {
  const clicks = new Map();
  function div() {
    let id;
    const element = new Proxy({
      id(value) { id = value; return element; },
      on_click(fn) { clicks.set(id, fn); return element; },
      when(condition, fn) { return condition ? fn(element) : element; },
    }, { get: (target, key) => target[key] ?? (() => element) });
    return element;
  }
  const BoardWithUI = runInNewContext(source.replace(/^import .*$/gm, "").replace("export default ", "") + "\nBoard",
    { View: class {}, div, h_flex: div });
  const b = new BoardWithUI();
  b.board = { projects: [{ key: "one" }], tasks: [] };
  b.project = "one";
  b.busy = new Set();
  b.tagFilter = new Set();
  b.input = div;
  b.saveUi = () => {};
  const calls = [];
  b.openPicker = (_, mode) => calls.push(mode);
  const cx = { notify() {}, stop_propagation() {} };
  b.view = "tasks";
  for (const next of ["lanes", "tasks"]) {
    clicks.clear();
    b.header({});
    assert.equal(clicks.has("add-task"), false);
    clicks.get("projects")({}, cx);
    clicks.get("view-" + next)({}, cx);
    assert.equal(b.view, next);
    assert.equal(b.currentProject(), "one");
  }
  assert.deepEqual(calls, ["filter", "filter"]);
});

test("the project editor can clear a task prefix", () => {
  const b = new Board();
  b.projectTitle = { value: () => "Example" };
  b.projectFolder = { value: () => "" };
  b.projectPrefix = { value: () => "" };
  b.picker = { edit: { key: "one", task_prefix: "MCP" } };
  const calls = [];
  b.changeProject = (_, args) => calls.push([...args]);
  b.saveProject();
  assert.deepEqual(calls, [["rename", "one", "--prefix", "", "--", "Example"]]);
});
