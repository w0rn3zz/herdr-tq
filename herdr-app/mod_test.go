package herdrapp

import (
	"bytes"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"
)

// Use the same module mode as Herdr, independent of Node's .js defaults.
// Herdr rejects imports and symlinks outside each mod directory.
func TestSharedProjectFilter(t *testing.T) {
	board, err := Mod.ReadFile("tq-board/project-filter.js")
	if err != nil {
		t.Fatal(err)
	}
	spaces, err := Mod.ReadFile("tq-spaces/project-filter.js")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(board, spaces) {
		t.Fatal("copy tq-board/project-filter.js to tq-spaces")
	}
}

func TestModSyntax(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node: cannot check the mod syntax")
	}
	for _, name := range []string{"tq-usage/main.js", "tq-usage/ru.js", "tq-usage/metrics.js", "tq-board/project-filter.js", "tq-board/main.js", "tq-spaces/main.js", "tq-spaces/spaces.js", "tq-spaces/bindings.js"} {
		src, err := Mod.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command(node, "--input-type=module", "--check")
		cmd.Stdin = bytes.NewReader(src)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("%s does not parse:\n%s", name, out)
		}
	}
}

func TestCreateProjectFromFolder(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node: cannot test board actions")
	}
	src, err := Mod.ReadFile("tq-board/main.js")
	if err != nil {
		t.Fatal(err)
	}
	script := `import assert from "node:assert/strict";
class View {}
` + regexp.MustCompile(`(?m)^import .*;`).ReplaceAllString(string(src), "") + `
for (const name of ["", "  ", "Custom"]) {
  const calls = [];
  const board = new Board();
  board.picker = { edit: {} };
  board.projectPrefix = { value: () => "" };
  board.projectTitle = { value: () => name };
  board.projectFolder = { value: () => "/tmp/Demo" };
  board.changeProject = (_, args) => calls.push(args);
  board.saveProject({});
  assert.deepEqual(calls, [name.trim()
    ? ["init", "--name", "Custom", "--", "/tmp/Demo"]
    : ["init", "--", "/tmp/Demo"]]);
}
`
	cmd := exec.Command(node, "--input-type=module")
	cmd.Stdin = strings.NewReader(script)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("creating project from folder: %v\n%s", err, out)
	}
}

func TestSpaceGrouping(t *testing.T) {
	test, err := os.ReadFile("testdata/grouping.js")
	if err != nil {
		t.Fatal(err)
	}
	runSpacesTest(t, string(test))
}

func runSpacesTest(t *testing.T, test string) {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node: cannot test space bindings")
	}
	imports := regexp.MustCompile(`(?m)^import .*;`)
	var script strings.Builder
	script.WriteString("class View {}\n")
	for _, name := range []string{"tq-spaces/bindings.js", "tq-spaces/spaces.js", "tq-spaces/main.js"} {
		src, err := Mod.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		script.Write(imports.ReplaceAll(src, nil))
	}
	script.WriteString(test)
	cmd := exec.Command(node, "--input-type=module")
	cmd.Stdin = strings.NewReader(script.String())
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("spaces: %v\n%s", err, out)
	}
}

func TestSpaceBindings(t *testing.T) {
	runSpacesTest(t, `
import assert from "node:assert/strict";
const home = () => "/home";
const panes = () => [];
const checking = () => true;
const spaces = () => ["planner", "dev", "test", "ordinary", "other"].map(id => ({
  id, name: "Same", folder: id === "dev" ? "/outside/worktree" : "/projects/one"
}));
const task = { key: "A", title: "First", project: "one", session_space: "planner", subtasks: [
  { suffix: "code", space: "dev", worktrees: ["/outside/worktree"] },
  { suffix: "tests", space: "test" }, { suffix: "pending" }
] };
const board = { data_dir: "/home/.local/share/tq", tasks: [task, { key: "B", session_space: "other" }] };
let pending, marker = 0, calls = 0, fail = false;
const cx = { spawn(fn) { pending = fn(cx); }, notify() {} };
const readTextFile = async path => path.endsWith("/changed") ? String(marker) : "/bin/tq";
async function exec(bin, args) {
  calls++;
  assert.equal(bin, "/bin/tq");
  assert.deepEqual(args, ["board", "--all"]);
  return { code: 0, stdout: fail ? "invalid" : JSON.stringify(board) };
}
const list = new SpaceList(cx, false);
async function refresh() {
  list.bindings.refresh(cx);
  await pending;
  return list.ordered(spaces(), []).map(row => row.binding);
}
for (const project of ["one", "two", ""]) {
  marker++;
  if (project) task.project = project;
  else delete task.project;
  assert.deepEqual(await refresh(), [
    { key: "A", title: "First", project, role: "planner" },
    { key: "A", title: "First", project, role: "subtask", suffix: "code" },
    { key: "A", title: "First", project, role: "subtask", suffix: "tests" },
    undefined,
    { key: "B", title: undefined, project: "", role: "planner" },
  ]);
}
await refresh();
assert.equal(calls, 3);
marker++;
delete task.session_space;
task.subtasks[0].space = "new-dev";
fail = true;
assert.equal((await refresh())[0].key, "A");
fail = false;
const rows = await refresh();
assert.equal(rows[0], undefined);
assert.equal(rows[1], undefined);
assert.equal(list.bindings.bySpace.get("new-dev").suffix, "code");
assert.equal(list.bindings.bySpace.size, 3);
marker++;
task.session_space = "new-planner";
await refresh();
assert.equal(list.bindings.bySpace.get("new-planner").key, "A");
assert.equal(list.bindings.bySpace.has("planner"), false);
`)
}

func TestGlobalSpace(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node: cannot test the pinned space")
	}
	imports := regexp.MustCompile(`(?m)^import .*;`)
	var script strings.Builder
	for _, name := range []string{"bindings.js", "spaces.js", "main.js"} {
		src, err := Mod.ReadFile("tq-spaces/" + name)
		if err != nil {
			t.Fatal(err)
		}
		script.Write(imports.ReplaceAll(src, nil))
	}
	script.WriteString(`
import assert from "node:assert/strict";
const layoutOptions = () => ({});
const checking = () => true, home = () => "/home", panes = () => [];
let ready = true;
const machines = () => [{ name: null, layout: ready ? "ready" : "loading" }];
const stored = new Map();
const localStorage = { getItem: k => stored.get(k), setItem: (k,v) => stored.set(k,v) };
const user = { id: "user", name: "TQ" }, task = { id: "task" }, other = { id: "other" };
let live = [user, task, other], snapshot = live, pending, created = 0;
const spaces = () => snapshot;
const cx = { spawn(fn) { pending = fn(cx); }, notify() {} };
const calls = [];
const run = (...args) => calls.push(args);
const notify = n => assert.fail(n.body);
async function exec(bin, args) {
  assert.equal(bin, "herdr-app");
  if (args[0] === "ls") return { code: 0, stdout: JSON.stringify({spaces: live}) };
  assert.deepEqual(args, ["do", "space.new", "--name", "TQ", "--folder", "/home"]);
  const space = "global" + ++created;
  live = [...live, {id: space, name: "TQ"}];
  return { code: 0, stdout: JSON.stringify({space}) };
}
function start() {
  const view = new TQSpaces();
  view.spaces = new SpaceList(cx, true);
  return view;
}
let view = start();
view.openGlobal(cx);
view.openGlobal(cx);
await pending;
assert.equal(created, 1);
view.openGlobal(cx);
await pending;
assert.deepEqual(calls.pop(), ["space.select", {id: "global1"}]);
snapshot = live;
view = start();
const list = view.spaces;
assert.equal(list.globalID, "global1");
list.bindings.projects = [{key: "one"}];
list.bindings.bySpace.set("task", {project:"one", key:"A"});
list.bindings.bySpace.set("global1", {project:"one"});
list.projectHeader = group => group.project.key;
list.orchestrator = () => "Orchestrator";
list.taskHeader = group => group.key;
list.boundSpace = list.row = list.compact = r => r.afterProjects ? { mt: () => r.w.id } : r.w.id;
for (const [key, count, expected] of [["", 3, ["one","Orchestrator","A","task","user","other"]], ["*", 2, ["user","other"]], ["one", 1, ["A","task"]]]) {
  list.bindings.project = key;
  view.openGlobal(cx);
  assert.deepEqual(calls.pop(), ["space.select", {id: "global1"}]);
  assert.equal(list.bindings.project, key);
  const ordinary = list.ordinary(snapshot);
  assert.equal(list.bindings.counts(ordinary).get(key), count);
  for (const narrow of [false,true]) assert.deepEqual(list.grouped({}, narrow, ordinary, [], {}), expected);
}
const pin = live.at(-1);
let colors = { user: "ansi3", global1: "#123456", closed: "ansi2" };
const shared = key => colors;
const setShared = (key, value) => {
  assert.equal(key, "space.colors");
  colors = value;
};
list.machinesLoaded = true;
list.bindings.project = "";
snapshot = [pin, user];
assert.deepEqual(list.rows({}, false, list.ordinary(snapshot), snapshot), ["one","Orchestrator","user"]);
assert.deepEqual(colors, { user: "ansi3", global1: "#123456" });
snapshot = [user];
list.rows({}, false, list.ordinary(snapshot), snapshot);
assert.deepEqual(colors, { user: "ansi3" });

snapshot = [pin, user, other, task];
user.folder = "main";
task.folder = "branch";
list.git['[null,"main"]'] = {repo:"repo"};
list.git['[null,"branch"]'] = {repo:"repo", linked:true};
list.bindings.checkedSpaces = new Set(snapshot.map(s => s.id));
list.ordered(list.ordinary(snapshot), []);
assert.deepEqual(calls, []);
list.bindings.bySpace.delete("task");
list.ordered(list.ordinary(snapshot), []);
assert.deepEqual(calls, [["space.move", {id:"task", index:3}]]);
snapshot = live = [user];
view = start();
assert.equal(created, 1);
ready = false;
view.openGlobal(cx);
assert.equal(created, 1);
ready = true;
view.openGlobal(cx);
view.openGlobal(cx);
await pending;
assert.equal(created, 2);
assert.deepEqual(view.spaces.ordinary(live), [user]);
`)
	cmd := exec.Command(node, "--input-type=module")
	cmd.Stdin = strings.NewReader("class View {}\n" + script.String())
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("global space: %v\n%s", err, out)
	}
}

func TestUsage(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node: cannot test usage")
	}
	imports := regexp.MustCompile(`(?m)^import .*;`)
	var script strings.Builder
	script.WriteString("class View {}\n")
	for _, name := range []string{"ru.js", "metrics.js", "main.js"} {
		src, err := Mod.ReadFile("tq-usage/" + name)
		if err != nil {
			t.Fatal(err)
		}
		script.Write(imports.ReplaceAll(src, nil))
	}
	test, err := os.ReadFile("testdata/usage.js")
	if err != nil {
		t.Fatal(err)
	}
	script.Write(test)
	cmd := exec.Command(node, "--input-type=module")
	cmd.Stdin = strings.NewReader(script.String())
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("usage: %v\n%s", err, out)
	}
}
