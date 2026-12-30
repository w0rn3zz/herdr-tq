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

test("new tasks use board selection and forward optional prefixes", () => {
  const b = new Board();
  const cx = { notify() {} };
  b.board = { projects: [{ key: "one" }], tasks: [] };
  const input = () => {
    let text;
    return { set_value(value) { text = value; }, value: () => text, focus() {} };
  };
  b.newTitle = input();
  b.newPrefix = input();
  b.handle = input();
  const calls = [];
  b.act = (cx, args, title, done) => {
    calls.push([...args]);
    done({ code: 0, body: { task: { key: "MCP-2" } } }, cx);
  };
  for (const project of ["one", "", "*"]) {
    b.project = project;
    b.newTask(cx);
    b.newTitle.set_value("Example");
    if (project !== "*") b.newPrefix.set_value("MCP");
    b.saveTask(cx);
    assert.equal(b.sel.key, "MCP-2");
  }
  assert.deepEqual(calls, [
    ["new", "--project", "one", "--prefix", "MCP", "--", "Example"],
    ["new", "--no-project", "--prefix", "MCP", "--", "Example"],
    ["new", "--no-project", "--", "Example"],
  ]);
  b.projectTitle = input();
  b.projectTitle.set_value("Example");
  b.projectFolder = input();
  b.projectFolder.set_value("");
  b.projectPrefix = input();
  b.projectPrefix.set_value("");
  b.picker = { edit: { key: "one", task_prefix: "MCP" } };
  b.changeProject = (cx, args) => calls.push([...args]);
  b.saveProject(cx);
  assert.deepEqual(calls.at(-1), ["rename", "one", "--prefix", "", "--", "Example"]);
});
