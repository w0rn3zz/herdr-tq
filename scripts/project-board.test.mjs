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

test("task creation prevents double submission", () => {
  const b = new Board();
  b.draft = { project: "" };
  b.newTitle = { value: () => " Test task " };
  const calls = [];
  b.act = (_, args) => calls.push([...args]);
  b.createTask();
  assert.equal(calls.length, 0);
  b.draft.project = "beta";
  b.createTask();
  b.createTask();
  assert.deepEqual(calls, [["new", "--project", "beta", "--", "Test task"]]);
});

test("All defaults to unassigned even if the CLI runs in a linked repository", () => {
  const b = new Board();
  b.board = { projects: [{ key: "one" }], tasks: [{ key: "a" }, { key: "b", project: "one" }] };
  b.newTitle = { set_value() {}, focus() {}, value: () => "Loose" };
  b.openDraft({ notify() {} });
  b.act = (_, args) => assert.deepEqual([...args], ["new", "--no-project", "--", "Loose"]);
  b.createTask();
  b.project = "*";
  assert.equal(b.projectTasks().length, 1);
  assert.equal(b.projectTasks()[0].key, "a");
});

test("the project editor saves a folder with the name and supports clearing it", () => {
  const b = new Board();
  const calls = [];
  b.changeProject = (_, args) => calls.push([...args]);
  b.projectTitle = { value: () => "Demo" };
  b.projectFolder = { value: () => "/src/demo" };
  b.picker = { edit: {} };
  b.saveProject();
  b.picker.edit = { key: "demo", path: "/src/demo" };
  b.projectFolder = { value: () => "" };
  b.saveProject();
  assert.deepEqual(calls, [
    ["new", "--path", "/src/demo", "--", "Demo"],
    ["rename", "demo", "--clear", "--", "Demo"],
  ]);
});
