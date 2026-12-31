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
      { key: "A", labels: {}, project: "one", session_space: "planner", subtasks: [{ space: "dev", suffix: "code" }, { space: "closed" }] },
      { key: "B", labels: {}, session_space: "loose" }, { key: "C", labels: {}, project: "two", session_space: "other", subtasks: [{ suffix: "code" }] },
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
  const clicks = new Map(), backgrounds = [];
  function div() {
    let id, border;
    const element = new Proxy({
      when(condition, fn) { return condition ? fn(element) : element; },
      border_color(value) { border = value; return element; },
      bg(color) { if (color && border === color) backgrounds.push(color); return element; },
      id(value) { id = value; return element; },
      on_click(fn) { clicks.set(id, fn); return element; },
    }, { get: (target, key) => target[key] ?? (() => element) });
    return element;
  }
  let now = 100;
  const host = {
    localStorage: { getItem: () => null, setItem() {} },
    Date: { now: () => now }, div, h_flex: div, v_flex: div, Textarea: { new: div },
    View: class {}, ScrollHandle: { new: () => ({}) }, checking: () => false,
    props: () => ({}), home: () => "/home", spaces: () => live, panes: () => [],
    layoutOptions: () => ({}), run: (...args) => stats.actions.push(args),
    hc: async () => ({ code: 1 }),
    readTextFile: async path => files.get(path) ?? null,
    async writeTextFile(path, text, expected) {
      if (host.beforeWrite) await host.beforeWrite(path, text);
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
      assert.deepEqual([...args].slice(-2), ["board", "--all"]);
      return { code: 0, stdout: JSON.stringify(snapshot) };
    },
  };
  function start(mod, modules, name) {
    const source = modules.map(m => readFileSync(new URL("../herdr-app/tq-" + mod + "/" + m + ".js", import.meta.url), "utf8"))
      .join("\n").replace(/^import .*$/gm, "").replace(/^export (default )?/gm, "");
    const instance = runInNewContext(source + "\nnew " + name + "()", { ...host });
    const cx = {
      redraws: 0, timers: [], stop_propagation() {}, bind_keys() {}, focus_handle: () => ({ focus() {} }),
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
    const row = label => ({ label, mt() { return this; } });
    list.projectHeader = group => row("project:" + group.project.key);
    const orchestrator = list.orchestrator.bind(list);
    list.orchestrator = project => row("orchestrator:" + project.key);
    list.taskHeader = group => row(group.key);
    list.boundSpace = list.compact = list.row = r => row(r.w.id);
    return {
      board, side, orchestrator, backgrounds, bindings: list.bindings,
      pick(key) { board.picker = { mode: "filter" }; board.pickProject(board.cx, key); },
      rows(narrow = false) { return Array.from(list.grouped({}, narrow, live, [], {}), r => r.label); },
    };
  }
  function demo() {
    host.props = () => ({ demo: true });
    const board = start("board", ["project-filter", "main"], "Board");
    host.props = () => ({});
    return board;
  }
  return { files, signal, live, snapshot, stats, open, demo, host, clicks, div, tick() { now++; } };
}

test("both mods migrate once, filter by Herdr ID, preserve board settings and restore on restart", async () => {
  const { open, files, stats, live, signal, snapshot } = fixture();
  const { board, side, bindings, pick, rows } = open();
  await flush();
  assert.equal(stats.writes, 1);
  assert.equal(board.view, "lanes");
  assert.equal(board.fullCols, true);
  assert.equal(board.currentProject(), "one");
  assert.deepEqual(rows(), ["A", "planner", "dev"]);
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
  assert.deepEqual(rows(true), ["ordinary", "B", "loose"]);
  assert.equal(side.spaces.activeAt, -1);
  pick("");
  await flush();
  assert.deepEqual(rows(), [
    "project:one", "orchestrator:one", "A", "planner", "dev",
    "project:two", "orchestrator:two", "C", "other",
    "ordinary", "B", "loose",
  ]);
  assert.equal(side.spaces.activeAt, 4);
  assert.equal(bindings.counts(live), counts);
  pick("two");
  await flush();
  assert.deepEqual(rows(), ["C", "other"]);
  assert.equal(stats.writes, 4);
  assert.equal(stats.commands, 2);
  assert.deepEqual(stats.actions, []);
  snapshot.tasks[0].project = "two";
  files.set(data + "/changed", "next");
  signal(data + "/changed");
  bindings.refresh(side.cx);
  await flush();
  assert.deepEqual(rows(), ["A", "planner", "dev", "C", "other"]);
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
  assert.equal(JSON.parse(files.get(file)).project, "two");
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

for (const first of ["board", "spaces"]) {
  for (const delayed of [false, true]) {
    test(`last click wins when ${first} starts first and its write finishes ${delayed ? "last" : "first"}`, async () => {
      const { files, open, host, tick, stats } = fixture();
      files.set(file, JSON.stringify({ project: "two" }));
      const { board, side, pick, bindings } = open();
      await flush();
      const choose = { board: pick, spaces: key => side.pickProject(key, side.cx) };
      let release;
      const gate = new Promise(done => { release = done; });
      host.beforeWrite = (_, text) => delayed && JSON.parse(text).project === "one" ? gate : undefined;
      choose[first]("one");
      if (delayed) tick();
      choose[first === "board" ? "spaces" : "board"]("*");
      await flush();
      release();
      await flush();
      assert.equal(JSON.parse(files.get(file)).project, "*");
      assert.equal(board.currentProject(), "*");
      assert.equal(bindings.currentProject(), "*");
      assert.equal(stats.commands, 2);
      assert.equal(stats.writes, delayed ? 1 : 2);
    });
  }
}

test("external selection closes hidden task and subtask panels without writing back", async () => {
  const { open, stats } = fixture();
  const { board, side } = open();
  await flush();
  board.taskPanel = () => "task";
  board.subPanel = () => "subtask";
  for (const suffix of [undefined, "code"]) {
    board.select(board.cx, { key: "A", suffix });
    assert.equal(board.panel(), suffix ? "subtask" : "task");
    side.pickProject("two", side.cx);
    await flush();
    assert.equal(board.panel(), null);
    assert.equal(board.sel, null);
    side.pickProject("one", side.cx);
    await flush();
  }
  assert.equal(stats.writes, 5);
});

test("demo view changes before migration preserve the legacy project", async () => {
  const { files, demo, open } = fixture();
  const preview = demo();
  await flush();
  preview.view = "tasks";
  preview.saveUi(preview.cx);
  await flush();
  await preview.close();
  assert.equal(files.has(file), false);
  assert.equal(JSON.parse(files.get(ui)).project, "one");
  const { board, bindings } = open();
  await flush();
  assert.equal(board.view, "tasks");
  assert.equal(board.currentProject(), "one");
  assert.equal(bindings.currentProject(), "one");
});

for (const hide of ["move", "external filter"]) {
  test(`restore unsaved titles and checks after ${hide} without leaking drafts across panels`, async () => {
    const { open, snapshot, clicks, div } = fixture();
    const { board, side } = open();
    await flush();
    const cx = board.cx;
    const field = () => ({ value() { return this.text; }, set_value(text) { this.text = text; }, focus() {} });
    board.titleEdit = field();
    board.obsEdit = field();
    board.text = board.input = div;
    board.button = (_, id, label, style, action) => {
      clicks.set(id, (_, cx) => action(cx));
      return div();
    };
    const click = id => clicks.get(id)({}, cx);
    function edit(key, suffix) {
      board.select(cx, { key, suffix });
      const ref = suffix ? key + "/" + suffix : key;
      board.titleRow({}, ref, "Saved", []);
      click("rename-" + ref);
      if (suffix) {
        board.check({}, ref, { check_text: "Saved check" });
        click("check-edit-btn");
      }
    }
    async function change(project) {
      if (hide === "move") {
        snapshot.tasks[0].project = project;
        await board.refresh(cx);
      } else {
        side.pickProject(project, side.cx);
        await flush();
      }
    }
    edit("A", "code");
    board.titleEdit.set_value("  Draft title ");
    board.obsEdit.set_value("First line\nSecond line\n");
    await change("two");
    assert.equal(board.panel(), null);
    edit("C", "code");
    assert.equal(board.titleEdit.value(), "Saved");
    assert.equal(board.obsEdit.value(), "Saved check");
    await change("one");
    edit("A");
    assert.equal(board.titleEdit.value(), "Saved");
    board.titleEdit.set_value("");
    await change("two");
    await change("one");
    edit("A", "code");
    assert.equal(board.titleEdit.value(), "  Draft title ");
    assert.equal(board.obsEdit.value(), "First line\nSecond line\n");
    board.escape(cx);
    board.escape(cx);
    edit("A", "code");
    assert.equal(board.titleEdit.value(), "Saved");
    assert.equal(board.obsEdit.value(), "Saved check");
    edit("A");
    assert.equal(board.titleEdit.value(), "");

    // A late save must not close another panel or discard edits typed after submission.
    const replies = [];
    board.act = (_, args, title, reply) => replies.push(reply);
    edit("A", "code");
    board.titleEdit.set_value("Submitted");
    board.obsEdit.set_value("Submitted check");
    board.saveTitle(cx);
    board.check({}, "A/code", { check_text: "Saved check" });
    click("check-save");
    board.obsEdit.set_value("Newer check");
    await change("two");
    edit("C", "code");
    replies.forEach(reply => reply({ code: 0 }));
    assert.equal(replies.length, 2);
    assert.equal(board.renaming.ref, "C/code");
    assert.equal(board.editing.ref, "C/code");
    await change("one");
    edit("A", "code");
    assert.equal(board.titleEdit.value(), "Saved");
    assert.equal(board.obsEdit.value(), "Newer check");
  });
}

for (const first of ["filter", "snapshot"]) {
  for (const suffix of [undefined, "code"]) {
    test(`directly opened ${suffix ? "subtask" : "task"} survives startup with ${first} first`, async () => {
      const { host, files, open, signal, stats } = fixture();
      files.set(file, JSON.stringify({ project: "one" }));
      host.props = () => ({ selected: "C", suffix });
      let release;
      const gate = new Promise(done => { release = done; });
      const { exec, readTextFile } = host;
      if (first === "filter") host.exec = (...args) => gate.then(() => exec(...args));
      else host.readTextFile = path => path === file ? gate.then(() => readTextFile(path)) : readTextFile(path);
      const { board, side } = open();
      board.taskPanel = (_, task) => task.key;
      board.subPanel = (_, task, sub) => task.key + "/" + sub.suffix;
      await flush();
      release();
      await flush();
      const expected = suffix ? "C/code" : "C";
      assert.equal(board.panel(), expected);
      assert.equal(board.currentProject(), "one");
      signal(file);
      await board.refresh(board.cx);
      await flush();
      assert.equal(board.panel(), expected);
      assert.equal(stats.writes, 0);
      side.pickProject("*", side.cx);
      await flush();
      assert.equal(board.panel(), null);
      assert.equal(stats.writes, 1);
    });
  }
}

test("moving a directly opened task ends its startup exception", async () => {
  const { host, open, snapshot } = fixture();
  host.props = () => ({ selected: "C" });
  const { board } = open();
  await flush();
  assert.equal(board.sel.key, "C");
  delete snapshot.tasks.find(t => t.key === "C").project;
  await board.refresh(board.cx);
  assert.equal(board.sel, null);
});

test("a second filter selection before the snapshot arrives supersedes the direct link", async () => {
  const { host, open } = fixture();
  host.props = () => ({ selected: "C", suffix: "code" });
  let release;
  const gate = new Promise(done => { release = done; });
  const exec = host.exec;
  host.exec = (...args) => gate.then(() => exec(...args));
  const { board, side } = open();
  await flush();
  assert.equal(board.project, "one");
  side.pickProject("*", side.cx);
  await flush();
  assert.equal(board.project, "*");
  release();
  await flush();
  assert.equal(board.sel, null);
});

test("project management and shared filters never start a session", async () => {
  const { open, clicks, stats, div } = fixture();
  const { board, side, pick, bindings } = open();
  await flush();
  board.input = div;
  board.dialog = () => {};
  board.picker = { edit: { key: "one", repos: [] } };
  board.projectEditor({});
  for (const id of ["project-save", "archive", "link-repo"]) assert.ok(clicks.has(id));
  const buttons = () => [...clicks.keys()].filter(id => id?.startsWith("project-session"));
  assert.deepEqual(buttons(), []);
  for (const key of ["", "*", "two", "one"]) {
    if (key === "*" || key === "one") side.pickProject(key, side.cx);
    else pick(key);
    await flush();
    assert.equal(bindings.currentProject(), key);
    assert.equal(board.currentProject(), key);
    clicks.clear();
    board.header({});
    assert.deepEqual(buttons(), key && key !== "*" ? ["project-session-" + key] : []);
  }
  assert.equal(stats.commands, 2);
  assert.deepEqual(stats.actions, []);
});

test("board and Spaces focus the CLI terminal in either order and after closing a Space", async () => {
  const { open, clicks, stats, host, live, snapshot, div, signal } = fixture();
  const exec = host.exec, calls = [];
  let started = 0;
  host.exec = async (bin, args) => {
    if (args[0] !== "project") return exec(bin, args);
    calls.push([...args]);
    const project = snapshot.projects.find(p => p.key === args[2]);
    const reused = live.some(s => s.id === project.session_space);
    if (!reused) {
      project.session_space = "space-" + ++started;
      project.session_tab = "tab-" + started;
      live.push({ id: project.session_space });
      signal(data + "/changed");
    }
    return { code: 0, stdout: JSON.stringify({ terminal: project.session_tab, reused }) };
  };
  const { board, side, pick, orchestrator, backgrounds, bindings } = open();
  await flush();
  board.input = div;
  function header(key, active) {
    clicks.clear();
    backgrounds.length = 0;
    board.header({ closable: "green" });
    assert.equal(backgrounds.includes("green"), active);
    return () => clicks.get("project-session-" + key)({}, board.cx);
  }
  for (const [key, boardFirst] of [["one", true], ["two", false]]) {
    pick(key);
    await flush();
    const fromSpaces = () => {
      const project = bindings.projects.find(p => p.key === key);
      orchestrator(project, live.find(s => s.id === project.session_space), {}, false);
      clicks.get("orchestrator-" + key)({}, side.cx);
    };
    const before = started;
    async function launch(useBoard, alreadyOpen, expectedStarts) {
      const fromBoard = header(key, alreadyOpen);
      const count = calls.length;
      if (useBoard) {
        fromBoard();
        header(key, alreadyOpen)();
      } else {
        fromSpaces();
        fromSpaces();
      }
      await flush();
      assert.equal(calls.length, count + 1);
      assert.deepEqual(calls.at(-1), ["project", "session", key, "--json"]);
      assert.equal(started, before + expectedStarts);
      assert.equal(stats.actions.length, calls.length);
      const [action, target] = stats.actions.at(-1);
      assert.equal(action, "pane.focus");
      assert.equal(target.terminal, "tab-" + started);
      header(key, true);
    }
    await launch(boardFirst, false, 1);
    await launch(!boardFirst, true, 1);
    await launch(!boardFirst, true, 1);
    live.pop();
    await launch(boardFirst, false, 2);
  }
});

test("a direct agent request stays answerable outside the selected project", async () => {
  const { host, snapshot, open, clicks, div } = fixture();
  host.props = () => ({ selected: "C" });
  host.InputState = { new: () => ({ on() {}, value: () => "Proceed" }) };
  snapshot.tasks[2].requests = [{ id: 42, kind: "question", sub: "code", text: "Continue?" }];
  const { board, bindings } = open();
  await flush();
  board.text = board.input = div;
  board.taskPanel = (t, task) => board.requestBox(t, task, task.requests[0]);
  const calls = [];
  board.act = (_, args) => calls.push([...args]);
  board.panel({});
  clicks.get("answer-send-42")({}, board.cx);
  assert.deepEqual(calls, [["resolve", "42", "--answer", "Proceed"]]);
  assert.equal(board.currentProject(), "one");
  assert.equal(bindings.currentProject(), "one");
});
