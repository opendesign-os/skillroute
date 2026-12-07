package clients

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type shell struct {
	calls     [][]string
	installed bool
}

func (s *shell) run(argv []string) error {
	s.calls = append(s.calls, argv)
	switch {
	case slices.Contains(argv, "get"):
		if !s.installed {
			return errors.New("not found")
		}
	case slices.Contains(argv, "add"):
		s.installed = true
	case slices.Contains(argv, "remove"):
		if !s.installed {
			return errors.New("not found")
		}
		s.installed = false
	}
	return nil
}

func hosts(t *testing.T) (*Hosts, *shell, string) {
	t.Helper()
	home := t.TempDir()
	s := &shell{}
	h, err := OpenHosts(home, s.run, func(name string) bool { return name == "claude" })
	if err != nil {
		t.Fatal(err)
	}
	return h, s, home
}

func host(t *testing.T, h *Hosts, name string) Host {
	t.Helper()
	found, ok := h.Find(name)
	if !ok {
		t.Fatalf("no manifest for %s", name)
	}
	return found
}

func TestManifests(t *testing.T) {
	h, _, _ := hosts(t)
	var names []string
	for _, host := range h.List() {
		names = append(names, host.Name)
	}
	if !slices.Equal(names, []string{"claude-code", "codex", "cursor", "gemini"}) {
		t.Fatalf("manifests = %v", names)
	}
}

func TestClaudeCode(t *testing.T) {
	h, s, home := hosts(t)
	settings := filepath.Join(home, ".claude", "settings.json")
	if err := os.MkdirAll(filepath.Dir(settings), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(settings, []byte(`{"theme": "dark", "hooks": {"UserPromptSubmit": [{"hooks": [{"type": "command", "command": "other.sh"}]}]}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	claude := host(t, h, "claude-code")
	if !h.Detected(claude) {
		t.Fatal("claude on PATH should be detected")
	}
	for range 2 {
		if err := h.Install(claude, "/opt/skillroute/router"); err != nil {
			t.Fatal(err)
		}
	}
	add := []string{"claude", "mcp", "add", "--scope", "user", "skillroute", "--", "/opt/skillroute/router", "edge"}
	if !slices.EqualFunc(s.calls, [][]string{{"claude", "mcp", "get", "skillroute"}, add, {"claude", "mcp", "get", "skillroute"}, {"claude", "mcp", "remove", "--scope", "user", "skillroute"}, add}, slices.Equal) {
		t.Fatalf("calls = %q", s.calls)
	}
	var doc struct {
		Theme string `json:"theme"`
		Hooks map[string][]struct {
			Hooks []struct {
				Command string `json:"command"`
			} `json:"hooks"`
		} `json:"hooks"`
	}
	data, _ := os.ReadFile(settings)
	if err := json.Unmarshal(data, &doc); err != nil || doc.Theme != "dark" || len(doc.Hooks["UserPromptSubmit"]) != 2 || doc.Hooks["UserPromptSubmit"][1].Hooks[0].Command != `"/opt/skillroute/router" hook prompt` {
		t.Fatalf("settings = %s, %v", data, err)
	}
	if hooked, err := h.Hooked(claude); err != nil || !hooked {
		t.Fatalf("Hooked = %v, %v", hooked, err)
	}
	if err := h.Remove(claude); err != nil {
		t.Fatal(err)
	}
	data, _ = os.ReadFile(settings)
	if hooked, _ := h.Hooked(claude); hooked || !strings.Contains(string(data), "other.sh") || s.installed {
		t.Fatalf("after Remove: settings = %s, installed = %v", data, s.installed)
	}
}

func TestCursor(t *testing.T) {
	h, _, home := hosts(t)
	cursor := host(t, h, "cursor")
	if h.Detected(cursor) {
		t.Fatal("cursor should not be detected without ~/.cursor")
	}
	file := filepath.Join(home, ".cursor", "mcp.json")
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(`{"mcpServers": {"github": {"command": "gh-mcp"}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if !h.Detected(cursor) {
		t.Fatal("cursor should be detected once ~/.cursor exists")
	}
	if err := h.Install(cursor, `C:\tools\router.exe`); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(file)
	if installed, _ := h.Installed(cursor); !installed || !strings.Contains(string(data), `"command": "C:/tools/router.exe"`) || !strings.Contains(string(data), "gh-mcp") {
		t.Fatalf("mcp.json = %s", data)
	}
	if err := h.Remove(cursor); err != nil {
		t.Fatal(err)
	}
	data, _ = os.ReadFile(file)
	if installed, _ := h.Installed(cursor); installed || !strings.Contains(string(data), "gh-mcp") {
		t.Fatalf("after Remove: mcp.json = %s", data)
	}
}

func TestCodex(t *testing.T) {
	h, _, home := hosts(t)
	codex := host(t, h, "codex")
	file := filepath.Join(home, ".codex", "config.toml")
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		t.Fatal(err)
	}
	original := "model = \"gpt-5\"\n\n[mcp_servers.context7]\ncommand = \"npx\"\n"
	if err := os.WriteFile(file, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := h.Install(codex, "/usr/local/bin/router"); err != nil {
			t.Fatal(err)
		}
	}
	data, _ := os.ReadFile(file)
	if strings.Count(string(data), "[mcp_servers.skillroute]") != 1 || !strings.Contains(string(data), "command = \"/usr/local/bin/router\"\nargs = [\"edge\"]") || !strings.HasPrefix(string(data), original) {
		t.Fatalf("config.toml = %s", data)
	}
	if err := h.Remove(codex); err != nil {
		t.Fatal(err)
	}
	data, _ = os.ReadFile(file)
	if installed, _ := h.Installed(codex); installed || strings.TrimSpace(string(data)) != strings.TrimSpace(original) {
		t.Fatalf("after Remove: config.toml = %q", data)
	}
}

func TestGemini(t *testing.T) {
	h, s, _ := hosts(t)
	gemini := host(t, h, "gemini")
	if err := h.Install(gemini, "router"); err != nil {
		t.Fatal(err)
	}
	if !slices.EqualFunc(s.calls, [][]string{{"gemini", "mcp", "remove", "--scope", "user", "skillroute"}, {"gemini", "mcp", "add", "--scope", "user", "skillroute", "router", "edge"}}, slices.Equal) {
		t.Fatalf("calls = %q", s.calls)
	}
}
