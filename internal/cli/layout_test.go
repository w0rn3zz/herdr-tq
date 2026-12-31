package cli

import (
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const spacesBlock = `{"type":"block","id":"spaces","content":{"mod":"sheet-side","props":{"part":"spaces","extra":true}}}`
const implicitSpaces = `{"type":"block","content":{"mod":"sheet-side"}}`
const mainLayout = `{"type":"row","children":[{"type":"column","children":[` + spacesBlock + `,
 {"type":"block","content":{"mod":"sheet-side","props":{"part":"agents"}}}]}],"options":{"label":"Spaces"}}`

func writeFixture(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestInstallLayout(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, "layouts")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	main := filepath.Join(dir, "main.json")
	tq := filepath.Join(dir, "tq.json")
	shared := filepath.Join(home, "shared.json")
	writeFixture(t, main, mainLayout)
	writeFixture(t, shared, `{"layout":"main","other":9007199254740993}`)
	if created, err := installLayout(home); err != nil || !created {
		t.Fatalf("first install: %v %v", created, err)
	}
	if b, err := os.ReadFile(main); err != nil || string(b) != mainLayout {
		t.Fatalf("main changed: %s %v", b, err)
	}
	var got, want any
	b, err := os.ReadFile(tq)
	if err != nil || json.Unmarshal(b, &got) != nil || json.Unmarshal([]byte(strings.Replace(mainLayout, "sheet-side", "tq-spaces", 1)), &want) != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected layout: %s %v", b, err)
	}
	var state struct {
		Layout string
		Other  int64
	}
	if b, err := os.ReadFile(shared); err != nil || json.Unmarshal(b, &state) != nil || state.Layout != "tq" || state.Other != 9007199254740993 {
		t.Fatalf("shared state: %s %v", b, err)
	}
	writeFixture(t, tq, `{"custom":true}`)
	for _, name := range []string{"tq", "main", "terminals"} {
		state := `{"layout":"` + name + `"}`
		writeFixture(t, shared, state)
		if created, err := installLayout(home); err != nil || created {
			t.Fatalf("repeat: %v %v", created, err)
		}
		if b, err := os.ReadFile(shared); err != nil || string(b) != state {
			t.Fatalf("selection: %s %v", b, err)
		}
		if b, err := os.ReadFile(tq); err != nil || string(b) != `{"custom":true}` {
			t.Fatalf("custom layout: %s %v", b, err)
		}
	}
}

func TestInstallImplicitSpaces(t *testing.T) {
	const menu = `{"type":"block","content":{"mod":"sheet-side","props":{"menu":"space"}}}`
	for _, block := range []string{
		implicitSpaces,
		`{"type":"block","content":{"mod":"sheet-side","props":{}}}`,
		`{"type":"block","content":{"mod":"sheet-side","props":{"part":null}}}`,
		`{"type":"block","content":{"mod":"sheet-side","props":{"menu":false}}}`,
	} {
		home := t.TempDir()
		dir := filepath.Join(home, "layouts")
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		writeFixture(t, filepath.Join(dir, "main.json"), `{"type":"row","children":[`+menu+","+block+"]}")
		if created, err := installLayout(home); err != nil || !created {
			t.Fatalf("%s: created %v, error %v", block, created, err)
		}
		data, err := os.ReadFile(filepath.Join(dir, "tq.json"))
		if err != nil {
			t.Fatal(err)
		}
		var layout struct {
			Children []struct{ Content struct{ Mod string } }
		}
		if err := json.Unmarshal(data, &layout); err != nil {
			t.Fatal(err)
		}
		if len(layout.Children) != 2 || layout.Children[0].Content.Mod != "sheet-side" || layout.Children[1].Content.Mod != "tq-spaces" {
			t.Fatalf("unexpected layout: %s", data)
		}
	}
}

func TestInstallLayoutRetry(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, "layouts")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	shared := filepath.Join(home, "shared.json")
	for _, layout := range []string{
		"{", "{}",
		`{"children":[` + spacesBlock + "," + spacesBlock + "]}",
		`{"children":[` + implicitSpaces + "," + spacesBlock + "]}",
		mainLayout,
	} {
		writeFixture(t, filepath.Join(dir, "main.json"), layout)
		state := "{}"
		if layout == mainLayout {
			state = "null"
		}
		writeFixture(t, shared, state)
		if _, err := installLayout(home); err == nil {
			t.Fatalf("accepted %s and %s", layout, state)
		}
		if _, err := os.Stat(filepath.Join(dir, "tq.json")); !os.IsNotExist(err) {
			t.Fatal("left a partial installation")
		}
		if b, err := os.ReadFile(shared); err != nil || string(b) != state {
			t.Fatalf("shared state changed: %s %v", b, err)
		}
	}
	writeFixture(t, shared, "{}")
	if created, err := installLayout(home); err != nil || !created {
		t.Fatalf("retry: %v %v", created, err)
	}
}

func TestLayoutInRunningWindow(t *testing.T) {
	home := t.TempDir()
	// A full temporary directory path can exceed the Unix socket path limit on macOS.
	t.Chdir(home)
	listener, err := net.Listen("unix", "herdr-app.sock")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	if err := os.Mkdir("layouts", 0o755); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, "layouts/main.json", mainLayout)
	writeFixture(t, "herdr-app", `#!/bin/sh
echo "$*" >> calls
case "$1" in
 check) exit "$CHECK_RESULT" ;;
 do) exit 0 ;;
esac
exit 1
`)
	if err := os.Chmod("herdr-app", 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", home)
	t.Setenv("CHECK_RESULT", "1")
	if _, err := installLayout("."); err == nil {
		t.Fatal("ignored a failed mod check")
	}
	t.Setenv("CHECK_RESULT", "0")
	for _, want := range []bool{true, false} {
		if created, err := installLayout("."); err != nil || created != want {
			t.Fatalf("created: %v, error: %v", created, err)
		}
	}
	if calls, err := os.ReadFile("calls"); err != nil || string(calls) != "check mods/tq-spaces\ncheck mods/tq-spaces\ndo layout.switch --name tq\n" {
		t.Fatalf("commands: %s %v", calls, err)
	}
	if _, err := os.Stat("shared.json"); !os.IsNotExist(err) {
		t.Fatal("wrote shared state while Herdr was running")
	}
}

func TestUsageSidebar(t *testing.T) {
	const footer = `{"type":"block","id":"sidebar-footer","content":{"mod":"sheet-side","props":{"part":"foot"}}}`
	const layout = `{"type":"column","id":"sidebar","size":{"px":193},"children":[` + spacesBlock + `,` + footer + `]}`
	for _, upgrade := range []bool{false, true} {
		dir := t.TempDir()
		path := filepath.Join(dir, "layouts")
		if err := os.Mkdir(path, 0755); err != nil {
			t.Fatal(err)
		}
		target := filepath.Join(path, "tq.json")
		writeFixture(t, filepath.Join(path, "main.json"), layout)
		if upgrade {
			writeFixture(t, target, strings.Replace(layout, "sheet-side", "tq-spaces", 1))
			writeFixture(t, filepath.Join(dir, "shared.json"), `{"layout":"other"}`)
		}
		for i := 0; i < 2; i++ {
			created, err := installLayout(dir)
			if err != nil || created != (!upgrade && i == 0) {
				t.Fatalf("created %v, error %v", created, err)
			}
			b, err := os.ReadFile(target)
			if err != nil {
				t.Fatal(err)
			}
			var got struct {
				Size     struct{ Px int }
				Children []struct {
					ID      string
					Content struct{ Mod string }
				}
			}
			if err := json.Unmarshal(b, &got); err != nil || got.Size.Px != 193 || len(got.Children) != 3 ||
				got.Children[0].Content.Mod != "tq-spaces" || got.Children[1].Content.Mod != "tq-usage" ||
				got.Children[2].ID != "sidebar-footer" {
				t.Fatalf("unexpected layout %s: %v", b, err)
			}
			if upgrade {
				if b, err := os.ReadFile(filepath.Join(dir, "shared.json")); err != nil || string(b) != `{"layout":"other"}` {
					t.Fatal("changed selection")
				}
			}
		}
	}
}
