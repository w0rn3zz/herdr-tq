package herdrapp

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Herdr loads main.js as an ES module, so a syntax error means the board won't open. node --check
// catches it only for a .mjs file and silently passes a .js one.
func TestModSyntax(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node: cannot check the mod syntax")
	}
	src, err := Mod.ReadFile("tq-board/main.js")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "main.mjs")
	if err := os.WriteFile(path, src, 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(node, "--check", path).CombinedOutput(); err != nil {
		t.Fatalf("main.js does not parse:\n%s", out)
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
