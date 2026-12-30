import assert from "node:assert/strict";

const saved = new Map(), commands = [], scrolls = [];
const localStorage = { getItem: key => saved.get(key), setItem: (key, value) => saved.set(key, value) };
const ScrollHandle = { new: () => ({ scroll_to_item: index => scrolls.push(index) }) };
const run = (...args) => commands.push(args);
const home = () => "/home", checking = () => true, layoutOptions = () => ({});
const panes = () => [], machines = () => [], shared = () => ({}), setShared = () => {};
const cx = { notify() {} };
let open = ["dev", "other", "ordinary", "planner", "test"].map(id => ({
  id, name: "Same", folder: id, active: id === "test"
}));
const spaces = () => open;
const tasks = [
  { key: "A", title: "First", project: "one", session_space: "planner",
    subtasks: [{ suffix: "code", space: "dev" }, { suffix: "tests", space: "test" }] },
  { key: "B", title: "Second", subtasks: [{ suffix: "build", space: "other" }] },
];

// Capture the direct scroll children and handlers while ignoring GPUI styling.
let rows;
function div() {
  const values = { text: [] };
  const el = new Proxy(values, {
    get(obj, name) {
      if (name in obj) return obj[name];
      return (...args) => {
        if (name === "when" && args[0]) args[1](el);
        if (name === "child") obj.text.push(...(typeof args[0] === "string" ? [args[0]] : args[0].text));
        if (name === "children" && obj.props.id === "sheet-spaces") rows = args[0];
        obj.props[name] = args[0];
        return el;
      };
    },
  });
  values.props = {};
  return el;
}
const h_flex = div, v_flex = div, svg = div;
function start() {
  const view = new TQSpaces();
  view.init({}, cx);
  view.spaces.persist = true;
  Object.assign(view.spaces.bindings, {
    ...indexTasks(tasks), checkedSpaces: new Set(open.map(s => s.id)),
    plannerTitle: "Planner", projects: [{ key: "one", name: "One" }],
  });
  view.spaces.git['[null,"ordinary"]'] = { repo: "repo", name: "Same", branch: "main" };
  view.spaces.git['[null,"test"]'] = { repo: "repo", linked: true };
  return view;
}
let view = start();
function draw(project = "", narrow = false) {
  view.spaces.bindings.project = project;
  view.spaceList({ selected: "selected" }, narrow, false, narrow ? 40 : 260);
  return rows.map(r => r.text.join(""));
}
const click = i => rows[i].props.on_click({}, cx);
assert.deepEqual(draw(), ["A · First", "Planner", "code", "tests", "B · Second", "build", "Same"]);
assert.equal(scrolls.at(-1), 3);
click(5);
assert.deepEqual(commands.splice(0), [["space.select", { id: "other" }]]);
click(0);
assert.deepEqual(draw("one"), ["A · First3"]);
assert.equal(rows[0].props.bg, "selected");
assert.equal(scrolls.at(-1), 0);
assert.deepEqual(draw("*"), ["B · Second", "build", "Same"]);
assert.equal(view.spaces.activeAt, -1);
assert.deepEqual([...view.spaces.bindings.counts(open)], [["", 5], ["one", 3], ["*", 2]]);
assert.deepEqual(draw("one", true), ["A3"]);
view = start();
assert.deepEqual(draw("one", true), ["A3"]);
assert.equal(rows[0].props.tooltip, "A · First · 3");
click(0);
assert.deepEqual(draw("one", true), ["A", "Planner", "code", "tests"]);
assert.equal(scrolls.at(-1), 3);
click(3);
assert.deepEqual(commands.splice(0), [["space.select", { id: "test" }]]);

open = open.filter(w => w.id !== "planner");
open.find(w => w.id === "test").machine = "remote";
view = start();
draw("one");
assert.equal(rows[2].props.id, "space-dev");
assert.equal(rows[5].props.id, "space-test");
assert.equal(scrolls.at(-1), 5);
click(4);
draw("one");
assert.equal(rows.length, 5);
assert.equal(rows[4].props.bg, "selected");
assert.equal(scrolls.at(-1), 4);
assert.deepEqual(commands, []);

const linked = { id: "linked", folder: "linked", name: "Linked" };
const ordinary = open.find(w => w.id === "ordinary");
const dev = open.find(w => w.id === "dev");
open = [linked, dev, ordinary];
view = start();
view.spaces.git['[null,"linked"]'] = { repo: "repo", linked: true };
view.spaces.ordered(open, []);
assert.deepEqual(commands, []);
open = [dev, linked, ordinary];
view.spaces.ordered(open, []);
assert.deepEqual(commands, [["space.move", { id: "ordinary", index: 2 }]]);

commands.length = 0;
const readTextFile = async () => "unchanged";
let result, pending, notifications = 0;
const exec = async () => result;
const refreshCx = { spawn(fn) { pending = fn(refreshCx); }, notify() { notifications++; } };
const snapshot = tasks => ({ code: 0, stdout: JSON.stringify({ tasks, data_dir: "/home/.local/share/tq" }) });
open = [ordinary, { id: "unrelated", folder: "unrelated" }];
const list = new SpaceList(cx, false);
list.git = view.spaces.git;
result = snapshot([]);
list.bindings.refresh(refreshCx);
open.push(linked);
await pending;
list.ordered(open, []);
assert.deepEqual(commands, [], "a snapshot started before the agent appeared cannot authorize a move");

result = { code: 1 };
list.bindings.refresh(refreshCx);
await pending;
list.ordered(open, []);
assert.deepEqual(commands, [], "a failed refresh must leave moves blocked");

const starting = { mode: "tab", status: "running", terminal: "" };
result = snapshot([{ key: "C", subtasks: [{ suffix: "late", run: starting }] }]);
list.bindings.refresh(refreshCx);
await pending;
list.ordered(open, []);
assert.deepEqual(commands, [], "a successful snapshot before bindRun must not move the agent");

const bound = { suffix: "late", space: linked.id, run: { ...starting, terminal: "t1" } };
result = snapshot([{ key: "C", subtasks: [bound] }]);
list.bindings.refresh(refreshCx);
await pending;
assert.equal(list.ordered(open, [])[2].binding.key, "C");
assert.deepEqual(commands, []);

open = [ordinary, open[1], { ...linked, id: "plain" }];
list.ordered(open, []);
assert.deepEqual(commands, []);
notifications = 0;
list.bindings.refresh(refreshCx);
await pending;
assert.equal(notifications, 1, "unchanged bindings must still wake the list for a new ordinary Space");
list.ordered(open, []);
assert.deepEqual(commands, [["space.move", { id: "plain", index: 2 }]]);

commands.length = 0;
open[2] = { ...linked, id: "another" };
const retry = { suffix: "retry", space: "previous", run: starting };
result = snapshot([{ key: "C", subtasks: [bound, retry] }]);
list.bindings.refresh(refreshCx);
await pending;
list.ordered(open, []);
assert.deepEqual(commands, [], "a stale Space ID does not rule out a replacement Space");

retry.run = { ...starting, status: "failed" };
const background = { suffix: "watch", run: { ...starting, mode: "background" } };
result = snapshot([{ key: "C", subtasks: [bound, retry, background] }]);
notifications = 0;
list.bindings.refresh(refreshCx);
await pending;
assert.equal(notifications, 1, "ending a launch must wake the list even without a binding change");
list.ordered(open, []);
assert.deepEqual(commands, [["space.move", { id: "another", index: 2 }]]);
