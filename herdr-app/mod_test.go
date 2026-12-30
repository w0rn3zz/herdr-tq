package herdrapp

import (
	"bytes"
	"os/exec"
	"regexp"
	"strings"
	"testing"
)

// Use the same module mode as Herdr, independent of Node's .js defaults.
func TestModSyntax(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("no node: cannot check the mod syntax")
	}
	for _, name := range []string{"tq-board/main.js", "tq-spaces/main.js", "tq-spaces/spaces.js"} {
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
