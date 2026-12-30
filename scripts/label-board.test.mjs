import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { runInNewContext } from "node:vm";

const source = readFileSync(new URL("../herdr-app/tq-board/main.js", import.meta.url), "utf8")
  .replace(/^import .*$/gm, "").replace("export default ", "");
const epic = { id: 1, name: "epic:spaces", color: "#3478FF" };
const feature = { id: 2, name: "feature", color: "#348855" };

function fixture() {
  const clicks = new Map();
  const options = {};
  const cx = { notify() {}, stop_propagation() {}, spawn(fn) { return fn(cx); } };
  // Capture handlers by GPUI element ID without a native window.
  function div() {
    let id;
    const element = new Proxy({
      id(value) { id = value; return element; },
      flex_none() { this.fixed = true; return element; },
      max_h(value) { if (id === "tag-options") options.height = value; return element; },
      overflow_y_scroll() { if (id === "tag-options") options.scroll = true; return element; },
      on_scroll_wheel(fn) { if (id === "tag-picker-backdrop") options.wheel = fn; return element; },
      children(rows) { if (id === "tag-options") options.rows = rows; return element; },
      on_click(fn) { clicks.set(id, fn); return element; },
      when(condition, fn) { return condition ? fn(element) : element; },
    }, { get: (target, key) => target[key] ?? (() => element) });
    return element;
  }
  const Board = runInNewContext(source + "\nBoard", { View: class {}, div, h_flex: div, v_flex: div });
  const b = new Board();
  b.busy = new Set();
  b.tagFilter = new Set();
  b.input = div;
  b.findTag = { value: () => "", set_value() {}, focus() {} };
  b.tagName = { value: () => "", set_value() {}, focus() {} };
  b.board = { tags: [epic, feature], projects: [{ key: "one" }], tasks: [] };
  const render = () => { clicks.clear(); b.tagPicker({}); };
  const click = (id) => clicks.get(id)({}, cx);
  return { b, cx, clicks, render, click, options };
}

for (const key of [undefined, "L-1"]) {
  test(`long label lists keep full rows and support search and toggling in the ${key ? "task" : "filter"} picker`, () => {
    const { b, cx, clicks, render, click, options } = fixture();
    b.board.tags = Array.from({ length: 40 }, (_, i) => ({ ...feature, id: i + 1, name: "Label " + (i + 1) }));
    const last = b.board.tags.at(-1);
    const task = { key: "L-1", tags: [] };
    b.board.tasks.push(task);
    const calls = [];
    b.changeTags = (_, commands) => calls.push([...commands[0]]);
    b.openTags(cx, key);
    render();
    assert.equal(options.height, 260);
    assert.equal(options.scroll, true);
    let stopped = false;
    options.wheel({}, { stop_propagation() { stopped = true; } });
    assert.ok(stopped);
    assert.equal(options.rows.length, 40);
    assert.ok(options.rows.every((row) => row.fixed === true));
    click("tag-option-40");
    if (key) task.tags.push(last);
    else assert.deepEqual([...b.tagFilter], [last.id]);
    b.findTag.value = () => " LABEL 40 ";
    render();
    assert.equal(options.rows.length, 1);
    assert.equal(clicks.has("tag-option-1"), false);
    click("tag-option-40");
    assert.equal(b.tagFilter.size, 0);
    assert.deepEqual(calls, key ? [["add", key, "--", last.name], ["remove", key, "--", last.name]] : []);
  });
}

test("card clicks and label search compose with project, status and subtask search in both views", () => {
  const { b, cx, clicks, render, click } = fixture();
  const task = (key, tags, project = "one", stale = true, title = "Build") => ({
    key, tags, project, labels: { stale }, subtasks: [{ suffix: "api", title }, { suffix: "ui", title: "Design" }],
  });
  b.board.tasks = [
    task("a", [epic, feature]), task("b", [epic]), task("c", []),
    task("d", [epic, feature], "two"), task("e", [epic, feature], "one", false),
    task("f", [epic, feature], "one", true, "Review"),
  ];
  b.project = "one";
  b.query = "build";
  b.filter = "stale";
  for (const view of ["tasks", "lanes"]) {
    b.view = view;
    const visible = () => b.tasks().flatMap((t) =>
      (view === "tasks" ? b.taskHits(t) : b.laneSubs(t))?.map((s) => t.key + "/" + s.suffix) ?? []);
    b.tagPills({}, b.board.tasks[0], view);
    click(view + "-tag-a-1");
    assert.deepEqual(visible(), ["a/api", "b/api"]);
    b.openTags(cx);
    b.findTag.value = () => " FEAT ";
    render();
    assert.equal(clicks.has("tag-option-1"), false);
    click("tag-option-2");
    assert.deepEqual(visible(), ["a/api"]);
    render();
    click("reset-tags");
    assert.deepEqual(visible(), ["a/api", "b/api", "c/api"]);
  }
});

test("task options change individual assignments independently of the filter", () => {
  const { b, cx, render, click } = fixture();
  const task = { key: "L-1", tags: [epic] };
  b.board.tasks.push(task);
  b.tagFilter.add(feature.id);
  const calls = [];
  b.changeTags = (_, commands) => calls.push([...commands[0]]);
  b.openTags(cx, task.key);
  render();
  click("tag-option-2");
  task.tags.push(feature);
  render();
  click("tag-option-1");
  assert.deepEqual(calls, [["add", "L-1", "--", "feature"], ["remove", "L-1", "--", "epic:spaces"]]);
  assert.deepEqual([...b.tagFilter], [feature.id]);
});

test("catalog changes keep selected IDs through renames and retire deleted IDs", async () => {
  const { b, cx, render, click } = fixture();
  const calls = [];
  b.tq = async (args) => {
    if (args[0] === "board") return { code: 0, body: b.board };
    calls.push([...args]);
    return { code: 0, body: b.board.tags[0] };
  };
  b.openTags(cx);
  render();
  click("new-tag");
  b.tagName.value = () => "-priority";
  await b.saveTag(cx);
  b.tagFilter.add(epic.id);
  render();
  click("edit-tag-1");
  render();
  click("tag-color-#FBBF24");
  b.tagName.value = () => "epic:rooms";
  b.board.tags[0] = { ...epic, name: "epic:rooms" };
  await b.saveTag(cx);
  assert.deepEqual([...b.tagFilter], [epic.id]);
  assert.deepEqual(calls, [
    ["label", "new", "--color", "#3478FF", "--", "-priority", "--json"],
    ["label", "rename", "--", "epic:spaces", "--", "epic:rooms", "--json"],
    ["label", "color", "--", "epic:rooms", "#FBBF24", "--json"],
  ]);
  b.board.tags.shift();
  await b.refresh(cx);
  assert.equal(b.error, null);
  assert.equal(b.tagFilter.size, 0);
});

test("deleting a global label requires confirmation and can be cancelled", () => {
  const { b, cx, render, click } = fixture();
  const calls = [];
  b.changeTags = (_, commands) => calls.push([...commands[0]]);
  b.openTags(cx);
  render();
  click("edit-tag-1");
  render();
  click("delete-tag-button");
  render();
  click("cancel-delete");
  assert.equal(calls.length, 0);
  render();
  click("delete-tag-button");
  render();
  click("confirm-delete");
  assert.deepEqual(calls, [["delete", "--", "epic:spaces"]]);
});

test("Russian translations cover the label controls", () => {
  const ru = runInNewContext(source + "\nRU", { View: class {} });
  for (const [, key] of source.matchAll(/\btr\("([^"]+)"/g)) {
    if (/label|delete|reset/i.test(key)) assert.ok(ru[key], key);
  }
});
