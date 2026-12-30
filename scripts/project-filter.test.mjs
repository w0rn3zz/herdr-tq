import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { runInNewContext } from "node:vm";
import { setImmediate as flush } from "node:timers/promises";

const dir = "/home/.config/tq";
const file = dir + "/project-filter.json";
const ui = dir + "/board-ui.json";
const data = "/home/.local/share/tq";

function fixture() {
  const files = new Map([[ui, JSON.stringify({ project: "one", fullCols: true, view: "lanes" })]]);
  const watchers = new Map();
  const live = ["ordinary", "dev", "planner", "loose", "other"].map(id => ({
    id, name: "same", folder: "/same", active: id === "dev",
  }));
  const snapshot = {
    data_dir: data, projects: [{ key: "one" }, { key: "two" }, { key: "old", archived: true }],
    tasks: [
      { key: "A", project: "one", session_space: "planner", subtasks: [{ space: "dev" }, { space: "closed" }] },
      { key: "B", session_space: "loose" }, { key: "C", project: "two", session_space: "other" },
    ],
  };
  const stats = { commands: 0, writes: 0, actions: [] };
  function signal(path) {
    for (const [resolve, folder] of watchers) {
      if (path === folder || path.startsWith(folder + "/")) {
        watchers.delete(resolve);
        resolve([path]);
      }
    }
  }
  const host = {
    View: class {}, ScrollHandle: { new: () => ({}) }, checking: () => false,
    props: () => ({}), home: () => "/home", spaces: () => live, panes: () => [],
    layoutOptions: () => ({}), run: (...args) => stats.actions.push(args),
    hc: async () => ({ code: 1 }),
    readTextFile: async path => files.get(path) ?? null,
    async writeTextFile(path, text, expected) {
      if ((files.get(path) ?? null) !== expected) throw Error("stale");
      if (path === file) stats.writes++;
      files.set(path, text);
      signal(path);
    },
    watchFolder(folder) {
      let resolve;
      const watch = new Promise(done => { resolve = done; });
      watchers.set(resolve, folder);
      watch.cancel = () => { watchers.delete(resolve); resolve([]); };
      return watch;
    },
    async exec(_bin, args) {
      stats.commands++;
      assert.deepEqual([...args], ["board", "--all"]);
      return { code: 0, stdout: JSON.stringify(snapshot) };
    },
  };
  function start(mod, modules, name) {
    const source = modules.map(m => readFileSync(new URL("../herdr-app/tq-" + mod + "/" + m + ".js", import.meta.url), "utf8"))
      .join("\n").replace(/^import .*$/gm, "").replace(/^export (default )?/gm, "");
    const instance = runInNewContext(source + "\nnew " + name + "()", { ...host });
    const cx = {
      redraws: 0, timers: [], bind_keys() {}, focus_handle: () => ({ focus() {} }),
      timer: { every(ms) { cx.timers.push(ms); } },
      notify() { cx.redraws++; }, spawn(fn) { return fn(cx); },
    };
    instance.makeInputs = () => {};
    instance.init({}, cx);
    instance.cx = cx;
    return instance;
  }
  function open() {
    const side = start("spaces", ["project-filter", "bindings", "spaces", "main"], "TQSpaces");
    const board = start("board", ["project-filter", "main"], "Board");
    const list = side.spaces;
    list.compact = list.row = r => r.w.id;
    return {
      board, side, bindings: list.bindings,
      pick(key) { board.picker = { mode: "filter" }; board.pickProject(board.cx, key); },
      rows(narrow = false) { return [...list.grouped({}, narrow, live, [], {})]; },
    };
  }
  return { files, signal, live, snapshot, stats, open };
}

test("both mods migrate once, filter by Herdr ID, preserve board settings and restore on restart", async () => {
  const { open, files, stats, live, signal, snapshot } = fixture();
  const { board, side, bindings, pick, rows } = open();
  await flush();
  assert.equal(stats.writes, 1);
  assert.equal(board.view, "lanes");
  assert.equal(board.fullCols, true);
  assert.equal(board.currentProject(), "one");
  assert.deepEqual(rows(), ["dev", "planner"]);
  assert.deepEqual([...bindings.projects].map(p => p.key), ["one", "two"]);
  const counts = bindings.counts(live);
  assert.deepEqual([...counts.keys()].map(k => counts.get(k)), [5, 2, 2, 1]);
  board.tagFilter.add(9);
  side.pickProject("*", side.cx);
  await flush();
  assert.equal(board.currentProject(), "*");
  assert.ok(board.tagFilter.has(9));
  board.tagFilter.clear();
  assert.deepEqual([...board.projectTasks()].map(t => t.key), ["B"]);
  assert.deepEqual(rows(true), ["ordinary", "loose"]);
  assert.equal(side.spaces.activeAt, -1);
  pick("");
  await flush();
  assert.deepEqual(rows(), live.map(s => s.id));
  assert.equal(side.spaces.activeAt, 1);
  assert.equal(bindings.counts(live), counts);
  pick("two");
  await flush();
  assert.deepEqual(rows(), ["other"]);
  assert.equal(stats.writes, 4);
  assert.equal(stats.commands, 2);
  assert.deepEqual(stats.actions, []);
  snapshot.tasks[0].project = "two";
  files.set(data + "/changed", "next");
  signal(data + "/changed");
  bindings.refresh(side.cx);
  await flush();
  assert.deepEqual(rows(), ["dev", "planner", "other"]);
  assert.equal(bindings.counts(live).get("two"), 3);
  assert.equal(board.projectTasks().length, 2);
  assert.equal(bindings.counts(live.slice(1)).get("*"), 1);
  side.close();
  await board.close();
  const restored = open();
  await flush();
  assert.equal(restored.board.currentProject(), "two");
  assert.deepEqual(restored.rows(), rows());
  assert.equal(stats.writes, 4);
  restored.board.saveUi(restored.board.cx);
  await flush();
  assert.deepEqual(JSON.parse(files.get(ui)), { view: "lanes", fullCols: true });
  assert.deepEqual(JSON.parse(files.get(file)), { project: "two" });
});

test("rapid switches coalesce writes without feedback, board reloads or extra redraws", async t => {
  const { open, stats, signal, live } = fixture();
  const { board, side, bindings, pick, rows } = open();
  await flush();
  assert.deepEqual(board.cx.timers, [60000]);
  assert.deepEqual(side.cx.timers, [2000, 15000, 250]);
  const counts = bindings.counts(live);
  board.cx.redraws = side.cx.redraws = 0;
  const start = performance.now();
  for (let i = 0; i < 1000; i++) {
    pick(["two", "*", "", "one"][i % 4]);
    board.projectTasks();
  }
  pick("two");
  await flush();
  for (let i = 0; i < 1000; i++) {
    side.pickProject(["*", "one", "", "two"][i % 4], side.cx);
    assert.equal(bindings.counts(live), counts);
    rows();
  }
  side.pickProject("*", side.cx);
  await flush();
  t.diagnostic("2002 local switches with simulated I/O: " + (performance.now() - start).toFixed(1) + " ms");
  assert.equal(board.currentProject(), "*");
  assert.equal(stats.writes, 3);
  assert.equal(stats.commands, 2);
  for (const path of [file, ui, dir, file]) {
    signal(path);
    await flush();
  }
  assert.equal(stats.writes, 3);
  assert.equal(board.cx.redraws, 1002);
  assert.equal(side.cx.redraws, 1002);
  assert.deepEqual(stats.actions, []);
});
