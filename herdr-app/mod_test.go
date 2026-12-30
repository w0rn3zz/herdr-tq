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
	for _, name := range []string{"tq-board/project-filter.js", "tq-board/main.js", "tq-spaces/main.js", "tq-spaces/spaces.js", "tq-spaces/bindings.js"} {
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
