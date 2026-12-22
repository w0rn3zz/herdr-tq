import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { runInNewContext } from "node:vm";

// Load just the board class without the native Herdr modules.
const source = readFileSync(new URL("../herdr-app/tq-board/main.js", import.meta.url), "utf8");
const Board = runInNewContext("(" + source.split("export default ")[1] + ")", { View: class {} });

test("project and status filters compose in both views without hiding orphaned tasks in All", () => {
  const b = new Board();
  b.board = { profiles: { alpha: {}, beta: {} }, tasks: [
    { profile: "alpha", key: "a", labels: { stale: true } },
    { profile: "alpha", key: "b", labels: {} },
    { profile: "beta", key: "c", labels: { stale: true } },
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

test("creating a task requires a project and prevents double submission", () => {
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
  assert.deepEqual(calls, [["new", "Test task", "--profile", "beta"]]);
});
