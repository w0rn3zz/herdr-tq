import assert from "node:assert/strict";

const saved = new Map(), commands = [], scrolls = [];
const localStorage = { getItem: key => saved.get(key), setItem: (key, value) => saved.set(key, value) };
const ScrollHandle = { new: () => ({ scroll_to_item: index => scrolls.push(index) }) };
const menus = [];
const openOverlay = overlay => menus.push(overlay.props);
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

let rows, root;
function div() {
  const values = { text: [], nodes: [] };
  const el = new Proxy(values, {
    get(obj, name) {
      if (name in obj) return obj[name];
      return (...args) => {
        if (name === "when" && args[0]) args[1](el);
        if (name === "on_mouse_down") obj.mouseDown = args;
        if (name === "child" && typeof args[0] !== "string") obj.nodes.push(args[0]);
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
const h_flex = div, v_flex = div;
function svg(path) {
  const icon = div();
  icon.props.svg = path;
  return icon;
}
function start() {
  const view = new TQSpaces();
  view.init({}, cx);
  view.spaces.persist = true;
  Object.assign(view.spaces.bindings, {
    ...indexSpaces(tasks, []), checkedSpaces: new Set(open.map(s => s.id)),
    plannerTitle: "Planner", projects: [{ key: "one", name: "One" }],
  });
  view.spaces.git['[null,"ordinary"]'] = { repo: "repo", name: "Same", branch: "main" };
  view.spaces.git['[null,"test"]'] = { repo: "repo", linked: true };
  return view;
}
let view = start();
const graphite = {
  foreground: "#eeeeef", muted: "#aaa", selected: "#ffffff17", hover: "#303030", border: "#555555",
  ansi1: "#dc8c95", ansi2: "#a6bd91", ansi3: "#d8be87", ansi4: "#96b2d7", ansi5: "#b5a2ce", ansi6: "#8cbdc3",
};
const paper = {
  foreground: "#1b1b1e", muted: "#555555", selected: "#00000012", hover: "#eeeeee", border: "#cccccc",
  ansi1: "#c62a2a", ansi2: "#1a7f37", ansi3: "#8f5d00", ansi4: "#1f62d0", ansi5: "#7a45c8", ansi6: "#0f6f74",
};
function draw(project = "", narrow = false, theme = graphite) {
  view.spaces.bindings.project = project;
  root = view.spaceList(theme, narrow, false, narrow ? 40 : 260);
  return rows.map(r => r.text.join(""));
}
const click = i => rows[i].props.on_click({}, cx);
assert.deepEqual(draw(), ["One3…", "Orchestrator", "A· First", "Planner", "code", "tests", "B· Second", "build", "Same"]);
const color = header => header.nodes.find(node => node.props.text_color).props.text_color;
const firstColor = color(rows[2]);
assert.notEqual(firstColor, color(rows[6]));
assert.equal(rows[4].props.text_color, graphite.muted);
assert.equal(rows[5].props.text_color, graphite.foreground);
assert.equal(scrolls.at(-1), 5);
click(7);
assert.deepEqual(commands.splice(0), [["space.select", { id: "other" }]]);
click(2);
assert.deepEqual(draw("one"), ["A· First3"]);
assert.equal(rows[0].props.bg, graphite.selected);
assert.equal(scrolls.at(-1), 0);
assert.deepEqual(draw("*"), ["B· Second", "build", "Same"]);
assert.equal(view.spaces.activeAt, -1);
assert.deepEqual([...view.spaces.bindings.counts(open)], [["", 5], ["one", 3], ["*", 2]]);
assert.deepEqual(draw("one", true), ["A3"]);
assert.equal(color(rows[0]), firstColor);
view = start();
assert.deepEqual(draw("one", true), ["A3"]);
assert.equal(color(rows[0]), firstColor);
assert.equal(rows[0].props.tooltip, "A · First · 3");
click(0);
assert.deepEqual(draw("one", true), ["A", "Planner", "code", "tests"]);
assert.equal(scrolls.at(-1), 3);
click(3);
assert.deepEqual(commands.splice(0), [["space.select", { id: "test" }]]);

function checkSelection(theme, active) {
  for (const [i, row] of rows.slice(0, -1).entries()) {
    if (i === 0) continue;
    assert.equal(row.props.bg, i === active ? theme.selected : undefined);
    assert.equal("font_bold" in row.props, i === active);
    if (i === active) assert.equal(row.props.hover, undefined);
    else assert.equal(row.props.hover(div()).props.bg, theme.hover, row.props.id);
  }
  assert.equal(view.spaces.activeAt, active);
}

for (const theme of [graphite, paper]) {
  for (const narrow of [false, true]) {
    const render = () => draw("", narrow, theme);
    const labels = render();
    checkSelection(theme, 5);
    for (const i of [3, 4, 5, 7]) {
      const row = rows[i];
      assert.equal(row.nodes.at(-1).text[0], labels[i]);
      if (narrow) {
        assert.equal(row.nodes.length, 1);
        assert.equal(row.props.px, 2);
        assert.equal(row.props.pl, undefined);
      } else {
        const [line, icon] = row.nodes;
        assert.equal(line.props.w, 1);
        assert.equal(line.props.bg, theme.border);
        assert.ok(line.props.left < row.props.pl);
        assert.equal(line.props.h, i === 5 || i === 7 ? row.props.h / 2 : row.props.h);
        assert.equal(icon.props.svg, i === 3 ? "mods/tq-spaces/list.svg" : "mods/workspace-chrome/git-branch.svg");
      }
    }

    for (const [index, id] of [[7, "other"], [3, "planner"], [5, "test"]]) {
      const [button, handler] = rows[index].mouseDown;
      assert.equal(button, "right");
      handler();
      assert.deepEqual(menus.splice(0), [{ menu: "space", space: id }]);
      click(index);
      assert.deepEqual(commands.splice(0), [["space.select", { id }]]);
      for (const w of open) w.active = w.id === id;
      render();
      checkSelection(theme, index);

      const header = index === 7 ? 6 : 2;
      click(header);
      assert.equal(render().length, labels.length - (header === 6 ? 1 : 3));
      checkSelection(theme, header);
      click(header);
      assert.deepEqual(render(), labels);
      checkSelection(theme, index);
      assert.deepEqual(commands, []);
    }
  }
}

const title = "Long task name ".repeat(30);
for (const theme of [graphite, paper]) {
  const groups = Array.from({ length: 7 }, (_, i) => ({
    key: "TQ-" + (21 + i), title, members: [{}], folded: true,
  }));
  const colors = new Map();
  for (const group of groups) {
    const header = view.spaces.taskHeader(group, theme, false);
    const [, key, name, count] = header.nodes;
    assert.deepEqual(key.text, [group.key]);
    assert.ok(PALETTE.some(([token]) => theme[token] === color(header)));
    assert.ok("flex_initial" in key.props);
    assert.ok("flex_1" in name.props && "truncate" in name.props);
    assert.equal(header.props.text_color, theme.foreground);
    assert.equal(name.props.text_color, undefined);
    assert.equal(count.props.text_color, undefined);
    colors.set(group.key, color(header));
  }
  assert.ok(new Set(colors.values()).size < groups.length);
  for (const group of groups.reverse()) {
    const header = view.spaces.taskHeader({ ...group, active: true }, theme, true);
    assert.equal(header.props.bg, theme.selected);
    assert.equal(color(header), colors.get(group.key));
    assert.deepEqual(header.text, [group.key, "1"]);
    assert.equal(header.props.tooltip, group.key + " · " + title + " · 1");
  }
}

open.reverse();
for (const w of open) w.active = w.id === "dev";
draw();
assert.equal(color(rows.find(row => row.text[0] === "A")), firstColor);
open.reverse();
for (const w of open) w.active = w.id === "test";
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
assert.equal(rows[4].props.bg, graphite.selected);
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

commands.length = 0;
open = ["dev", "ordinary", "planner"].map(id => ({ id, folder: id, name: "Same" }));
view = start();
const projects = [{ key: "one", name: "One" }, { key: "two", name: "Two" }];
async function refreshSessions() {
  result = { code: 0, stdout: JSON.stringify({ tasks, projects, orchestrator_title: "Coordinator" }) };
  view.spaces.bindings.refresh(refreshCx);
  await pending;
}
await refreshSessions();
const pinned = () => root.nodes.find(n => n.props.id?.startsWith("orchestrator-"));
assert.deepEqual(draw(), ["One2…", "Coordinator", "A· First", "Planner", "code", "Two0…", "Coordinator", "Same"]);
assert.equal(pinned(), undefined);
rows[5].nodes[1].props.on_click();
assert.deepEqual(menus.splice(0), [{ manageProject: "two" }]);
rows[0].nodes[0].props.on_click({}, cx);
view = start();
await refreshSessions();
assert.deepEqual(draw(), ["One2…", "Two0…", "Coordinator", "Same"]);
assert.deepEqual(draw("one"), ["A· First", "Planner", "code"]);
assert.deepEqual(pinned().text, ["Coordinator"]);
draw();
rows[0].nodes[0].props.on_click({}, cx);
for (const project of projects) {
  project.session_space = "session-" + project.key;
  open.push({ id: project.session_space, name: "Same", active: project.key === "two" });
}
await refreshSessions();
assert.deepEqual(draw(), ["One3…", "Coordinator", "A· First", "Planner", "code", "Two1…", "Coordinator", "Same"]);
assert.equal(view.spaces.activeAt, 6);
assert.equal(rows[6].nodes[0].props.bg, graphite.ansi2);
rows[5].nodes[0].props.on_click({}, cx);
draw();
assert.equal(view.spaces.activeAt, 5);
assert.equal(rows[5].nodes[0].props.bg, graphite.selected);
rows[5].nodes[0].props.on_click({}, cx);
assert.deepEqual(draw("*"), ["Same"]);
assert.equal(pinned(), undefined);
assert.deepEqual([...view.spaces.bindings.counts(open)], [["", 5], ["one", 3], ["*", 1], ["two", 1]]);
const launches = [];
let terminal = "t2";
const bindings = view.spaces.bindings;
const tq = bindings.tq.bind(bindings);
bindings.tq = async (args, timeout) => {
  if (args[0] === "board") return tq(args, timeout);
  launches.push(args);
  return { code: 0, stdout: JSON.stringify({ terminal }) };
};
async function launch(row) {
  row.props.on_click({}, refreshCx);
  row.props.on_click({}, refreshCx);
  await pending;
  await pending;
  assert.deepEqual(launches.splice(0), [["project", "session", "two", "--json"]]);
  assert.deepEqual(commands.splice(0), [["pane.focus", { terminal }]]);
}
draw();
await launch(rows[6]);
for (const narrow of [false, true]) {
  assert.deepEqual(draw("two", narrow), []);
  assert.equal(pinned().props.tooltip, "Two · Coordinator");
  assert.equal(pinned().props.bg, graphite.selected);
  await launch(pinned());
}
projects[1].archived = true;
await refreshSessions();
assert.deepEqual(bindings.projects.map(p => p.key), ["one"]);
assert.deepEqual(draw(), ["One3…", "Coordinator", "A· First", "Planner", "code", "Two · Coordinator", "Same"]);
assert.deepEqual(draw("*"), ["Same"]);
assert.equal(bindings.counts(open).get("*"), 1);
projects[1].archived = false;
await refreshSessions();
open.pop();
assert.deepEqual(draw("two"), []);
assert.equal(pinned().nodes[0].props.bg, undefined);
assert.equal(bindings.counts(open).has("two"), false);
assert.deepEqual(launches, []);
terminal = "t3";
await launch(pinned());

for (let i = 0; i < 100; i++) {
  const id = "long-" + i;
  open.push({ id, name: id, active: i === 99 });
  tasks.push({ key: id, project: "one", session_space: id });
}
view = start();
await refreshSessions();
assert.equal(draw("one").length, 203);
assert.equal(scrolls.at(-1), 202);
assert.ok("flex_none" in pinned().props);
assert.equal(root.nodes.at(-1).props.id, "sheet-spaces");
assert.ok("overflow_y_scrollbar" in root.nodes.at(-1).props);
assert.equal(root.nodes.at(-2), pinned());

open = [
  { id: "session-one", name: "One", active: true },
  { id: "dev", name: "Agent", machine: "remote" },
];
view = start();
await refreshSessions();
function checkSharedSession(localCount, indicator) {
  const labels = draw();
  const sessions = rows.filter(r => r.props.tooltip === "One · Coordinator");
  assert.deepEqual(labels.filter(label => label.startsWith("One")), ["One" + localCount + "…", "One1…"]);
  assert.deepEqual(sessions.map(r => r.nodes[0].props.bg), [indicator, indicator]);
  assert.equal(view.spaces.activeAt, localCount ? rows.indexOf(sessions[0]) : -1);
  assert.equal(sessions[1].props.bg, undefined);
}
checkSharedSession(1, graphite.ansi2);
open.shift();
checkSharedSession(0, undefined);
