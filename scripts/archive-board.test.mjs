import { test } from "node:test";
import assert from "node:assert/strict";
import { mkdtempSync, readFileSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { spawnSync } from "node:child_process";
import { runInNewContext } from "node:vm";

const source = readFileSync(new URL("../herdr-app/tq-board/main.js", import.meta.url), "utf8")
  .replace(/^import .*$/gm, "").replace("export default ", "");

function fixture() {
  const clicks = new Map(), scroll = new Set(), messages = [], pending = [], texts = [];
  const cx = { notify() {}, stop_propagation() {}, spawn(fn) { pending.push(fn(cx)); } };
  function div() {
    let id;
    const element = new Proxy({
      id(value) { id = value; return element; },
      child(value) { if (typeof value === "string") texts.push(value); return element; },
      on_click(fn) { clicks.set(id, fn); return element; },
      overflow_y_scrollbar() { scroll.add(id); return element; },
      when(condition, fn) { return condition ? fn(element) : element; },
    }, { get: (target, key) => target[key] ?? (() => element) });
    return element;
  }
  const Board = runInNewContext(source + "\nBoard", {
    View: class {}, div, h_flex: div, v_flex: div, notify: (message) => messages.push(message.body),
  });
  const b = new Board();
  b.view = "tasks";
  b.busy = new Set();
  b.tagFilter = new Set();
  b.handle = { focus() {} };
  b.input = b.taskCard = div;
  b.search = { value: () => b.query };
  b.findArchived = { value: () => b.term, set_value(value) { b.term = value; }, focus() {} };
  const render = () => {
    clicks.clear();
    texts.length = 0;
    b.header({});
    b.taskBoard({});
    if (b.picker) b.pickerView({});
  };
  async function click(id) {
    render();
    assert.ok(clicks.has(id), id);
    clicks.get(id)({}, cx);
    while (pending.length) await pending.shift();
  }
  return { b, cx, click, render, clicks, scroll, messages, texts };
}

test("Done snapshots all filtered keys across scroll, supports cancel and refreshes on failure", async () => {
  const { b, click, render, clicks, scroll, messages, texts } = fixture();
  const tags = [{ id: 1, name: "UI" }, { id: 2, name: "Docs" }];
  const task = { project: "one", tags, labels: { stale: true }, status: "done", subtasks: [{ title: "Build" }] };
  const matching = Array.from({ length: 60 }, (_, i) => ({ ...task, key: "P-" + (i + 1) }));
  b.board = { projects: [{ key: "one", name: "First" }], tags, label_titles: { stale: "Stale" },
    tasks: [...matching, ...[{ project: "two" }, { tags: [tags[0]] }, { labels: {} }, { subtasks: [] }, { status: "backlog" }]
      .map((extra, i) => ({ ...task, key: "OTHER-" + i, ...extra }))] };
  b.project = "one";
  b.tagFilter = new Set([1, 2]);
  b.filter = "stale";
  b.query = "missing";
  render();
  assert.ok(!clicks.has("archive-all"));
  b.query = "build";
  const calls = [];
  b.tq = async (args) => {
    calls.push([...args]);
    return args[0] === "board" ? { code: 0, body: b.board } : { code: 1, body: { error: { message: "Task changed" } } };
  };
  await click("archive-all");
  assert.ok(scroll.has("list-done"));
  render();
  for (const text of ["Archive tasks from Done (60)?", "Project: First", "Labels: UI, Docs", "State: Stale", "Search: build"]) {
    assert.ok(texts.includes(text), text);
  }
  await click("archive-cancel");
  assert.equal(b.picker, null);
  assert.deepEqual(calls, []);
  await click("archive-all");
  b.board.tasks.push({ ...task, key: "NEW-1" });
  await click("archive-ok");
  assert.deepEqual(calls, [["archive", ...matching.map((x) => x.key), "--json"], ["board", "--all"]]);
  assert.deepEqual(messages, ["Task changed"]);
});

test("archive, search and restore with the local CLI and an isolated registry", async (t) => {
  const { b, cx, click, render, clicks, messages, texts } = fixture();
  const dir = mkdtempSync(join(tmpdir(), "board-archive-"));
  t.after(() => rmSync(dir, { recursive: true, force: true }));
  const bin = join(dir, "tq");
  const build = spawnSync("go", ["build", "-o", bin, "./cmd/tq"], { cwd: new URL("../", import.meta.url), encoding: "utf8" });
  assert.equal(build.status, 0, build.stderr);
  b.dataDir = dir;
  b.watch = () => {};
  b.tq = (args) => {
    const r = spawnSync(bin, args, { encoding: "utf8", env: { ...process.env, TQ_HOME: dir, TQ_CONFIG: join(dir, "config.toml") } });
    assert.equal(r.status, 0, r.stderr);
    return { code: 0, body: args[0] === "board" ? JSON.parse(r.stdout) : null };
  };
  b.tq(["init"]);
  for (const key of ["PROJ-1", "PROJ-2"]) {
    b.tq(["new", key === "PROJ-1" ? "Alpha" : "Beta", "--ticket", key, "--no-project"]);
    b.tq(["close", key, "--reason", "finished"]);
  }
  await b.refresh(cx);
  await click("archive-all");
  await click("archive-ok");
  assert.equal(b.board.tasks.length, 0);
  await click("board-menu-button");
  await click("open-archive");
  b.term = " ALPHA ";
  render();
  assert.ok(!clicks.has("restore-PROJ-2"));
  await click("restore-PROJ-1");
  render();
  assert.ok(texts.includes("Nothing found"));
  assert.equal(b.task("PROJ-1").status, "done");
  b.term = "proj-2";
  await click("restore-PROJ-2");
  render();
  assert.ok(texts.includes("No archived tasks"));
  assert.equal(b.task("PROJ-2").status, "done");
  assert.deepEqual(messages, []);
});

test("restore checks the refreshed board even when the CLI reports success", async () => {
  const { b, click, messages } = fixture();
  const task = { key: "P-1", title: "Test", status: "done", labels: {} };
  b.board = { tasks: [] };
  b.tq = async (args) => ({ code: 0, body: args[0] === "restore"
    ? { keys: [task.key], archived: false } : { tasks: args.includes("--archived") ? [task] : [] } });
  await click("board-menu-button");
  await click("open-archive");
  await click("restore-P-1");
  assert.deepEqual(messages, ["Could not verify the change after refreshing the board"]);
});
