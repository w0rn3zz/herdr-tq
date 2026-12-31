package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"go.asvdev.tech/herdr-tq/internal/i18n"
)

func installLayout(home string) (bool, error) {
	dir := filepath.Join(home, "layouts")
	path := filepath.Join(dir, "tq.json")
	info, err := os.Lstat(path)
	existing := err == nil
	src := filepath.Join(dir, "main.json")
	if existing {
		if !info.Mode().IsRegular() {
			return false, nil
		}
		src = path
	} else if !os.IsNotExist(err) {
		return false, err
	}
	raw, err := os.ReadFile(src)
	if err != nil {
		return false, err
	}
	var root map[string]any
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	valid := json.Valid(raw) && dec.Decode(&root) == nil
	if existing {
		if !valid || !addUsage(root) {
			return false, nil
		}
	} else {
		if !valid || replaceSpaces(root) != 1 {
			return false, i18n.Errorf("expected exactly one sheet-side Spaces block in layouts/main.json")
		}
		addUsage(root)
	}
	tmp, err := writeLayoutJSON(dir, root)
	if err != nil {
		return false, err
	}
	defer os.Remove(tmp)
	if existing {
		// Herdr may save a resize while setup is running.
		current, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(current, raw) {
			return false, err
		}
		return false, os.Rename(tmp, path)
	}
	// Publish a complete file to Herdr's watcher without replacing a concurrent install.
	if err = os.Link(tmp, path); errors.Is(err, os.ErrExist) {
		return false, nil
	} else if err != nil {
		return false, err
	}
	if err = selectLayout(home); err != nil {
		// A retry must still count as the first installation.
		return false, errors.Join(err, os.Remove(path))
	}
	return true, nil
}

func addUsage(root map[string]any) bool {
	var sidebar map[string]any
	var spaces, taken bool
	var visit func(map[string]any, bool)
	visit = func(node map[string]any, inSidebar bool) {
		content, _ := node["content"].(map[string]any)
		if node["id"] == "sidebar" && node["type"] == "column" {
			sidebar = node
			inSidebar = true
		}
		spaces = spaces || (inSidebar && content["mod"] == "tq-spaces")
		taken = taken || node["id"] == "tq-usage" || content["mod"] == "tq-usage"
		children, _ := node["children"].([]any)
		for _, child := range children {
			block, _ := child.(map[string]any)
			visit(block, inSidebar)
		}
	}
	visit(root, false)
	if !spaces || taken {
		return false
	}
	children, _ := sidebar["children"].([]any)
	for i, child := range children {
		block, _ := child.(map[string]any)
		if block["id"] != "sidebar-footer" {
			continue
		}
		usage := map[string]any{
			"type": "block", "id": "tq-usage", "size": map[string]int{"px": 36},
			"content": map[string]any{"mod": "tq-usage", "props": map[string]string{"language": i18n.Language()}},
		}
		sidebar["children"] = slices.Insert(children, i, any(usage))
		return true
	}
	return false
}

func isSpacesPart(props map[string]any) bool {
	// sheet-side handles menus before applying the default part.
	menu := props["menu"]
	if number, ok := menu.(json.Number); ok {
		menu, _ = number.Float64()
	}
	switch menu {
	case nil, false, "", 0.0:
		return props["part"] == nil || props["part"] == "spaces"
	}
	return false
}

func replaceSpaces(node map[string]any) int {
	count := 0
	content, _ := node["content"].(map[string]any)
	props, _ := content["props"].(map[string]any)
	if node["type"] == "block" && content["mod"] == "sheet-side" && isSpacesPart(props) {
		content["mod"] = "tq-spaces"
		count++
	}
	children, _ := node["children"].([]any)
	for _, child := range children {
		block, _ := child.(map[string]any)
		count += replaceSpaces(block)
	}
	return count
}

func selectLayout(home string) error {
	// A running window owns shared.json and overwrites external edits.
	socket := filepath.Join(home, "herdr-app.sock")
	if _, err := os.Stat(socket); os.IsNotExist(err) {
		return saveLayoutSelection(home)
	}
	conn, err := net.DialTimeout("unix", socket, time.Second)
	if err == nil {
		conn.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		// Check before switching so a broken mod cannot replace the working sidebar.
		check := exec.CommandContext(ctx, "herdr-app", "check", filepath.Join(home, "mods", "tq-spaces"))
		check.Env = append(os.Environ(), "HERDR_APP_HOME="+home)
		if out, err := check.CombinedOutput(); err != nil {
			return i18n.Errorf("tq-spaces check failed: %v %s", err, strings.TrimSpace(string(out)))
		}
		cmd := exec.CommandContext(ctx, "herdr-app", "do", "layout.switch", "--name", "tq")
		cmd.Env = check.Env
		if out, err := cmd.CombinedOutput(); err != nil {
			return i18n.Errorf("could not select the tq layout: %v %s", err, strings.TrimSpace(string(out)))
		}
		return nil
	}
	if !errors.Is(err, os.ErrNotExist) && !errors.Is(err, syscall.ECONNREFUSED) {
		return err
	}
	return saveLayoutSelection(home)
}

func saveLayoutSelection(home string) error {
	path := filepath.Join(home, "shared.json")
	data, err := os.ReadFile(path)
	state := map[string]json.RawMessage{}
	if err == nil {
		if json.Unmarshal(data, &state) != nil || state == nil {
			return i18n.Errorf("could not parse Herdr shared.json")
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	state["layout"] = json.RawMessage(`"tq"`)
	tmp, err := writeLayoutJSON(home, state)
	if err != nil {
		return err
	}
	defer os.Remove(tmp)
	return os.Rename(tmp, path)
}

func writeLayoutJSON(dir string, value any) (string, error) {
	tmp, err := os.CreateTemp(dir, ".tq-*")
	if err != nil {
		return "", err
	}
	enc := json.NewEncoder(tmp)
	enc.SetIndent("", "  ")
	if err = errors.Join(enc.Encode(value), tmp.Close()); err != nil {
		os.Remove(tmp.Name())
		return "", err
	}
	return tmp.Name(), nil
}
