package clients

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

const (
	entry       = "skillroute"
	hookEvent   = "UserPromptSubmit"
	hookCommand = " hook prompt"
)

//go:embed hosts/*.yaml
var manifests embed.FS

type Host struct {
	Name    string `yaml:"name"`
	Title   string `yaml:"title"`
	Detect  string `yaml:"detect"`
	Command *struct {
		Install []string `yaml:"install"`
		Remove  []string `yaml:"remove"`
		Check   []string `yaml:"check"`
	} `yaml:"command"`
	File *struct {
		Path   string `yaml:"path"`
		Format string `yaml:"format"`
		Key    string `yaml:"key"`
	} `yaml:"file"`
	Hook string `yaml:"hook"`
}

type Hosts struct {
	home string
	run  func(argv []string) error
	look func(name string) bool
	list []Host
}

func NewHosts() (*Hosts, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	run := func(argv []string) error {
		output, err := exec.Command(argv[0], argv[1:]...).CombinedOutput()
		if err != nil {
			return fmt.Errorf("%s：%w %s", strings.Join(argv, " "), err, strings.TrimSpace(string(output)))
		}
		return nil
	}
	look := func(name string) bool {
		_, err := exec.LookPath(name)
		return err == nil
	}
	return OpenHosts(home, run, look)
}

func OpenHosts(home string, run func([]string) error, look func(string) bool) (*Hosts, error) {
	h := &Hosts{home: home, run: run, look: look}
	files, err := fs.Glob(manifests, "hosts/*.yaml")
	if err != nil {
		return nil, err
	}
	for _, file := range files {
		data, err := manifests.ReadFile(file)
		if err != nil {
			return nil, err
		}
		var host Host
		decoder := yaml.NewDecoder(strings.NewReader(string(data)))
		decoder.KnownFields(true)
		if err := decoder.Decode(&host); err != nil {
			return nil, fmt.Errorf("宿主清单 %s 格式错误：%w", file, err)
		}
		h.list = append(h.list, host)
	}
	return h, nil
}

func (h *Hosts) List() []Host {
	return h.list
}

func (h *Hosts) Find(name string) (Host, bool) {
	i := slices.IndexFunc(h.list, func(host Host) bool { return host.Name == name })
	if i < 0 {
		return Host{}, false
	}
	return h.list[i], true
}

func (h *Hosts) Detected(host Host) bool {
	if strings.HasPrefix(host.Detect, "~") {
		_, err := os.Stat(h.expand(host.Detect))
		return err == nil
	}
	return h.look(host.Detect)
}

func (h *Hosts) Install(host Host, router string) error {
	if err := h.Remove(host); err != nil {
		return err
	}
	switch {
	case host.Command != nil:
		if err := h.run(fill(host.Command.Install, router)); err != nil {
			return err
		}
	case host.File != nil && host.File.Format == "json":
		err := edit(h.expand(host.File.Path), func(doc map[string]any) bool {
			servers, _ := doc[host.File.Key].(map[string]any)
			if servers == nil {
				servers = map[string]any{}
			}
			servers[entry] = map[string]any{"command": filepath.ToSlash(router), "args": []string{"edge"}}
			doc[host.File.Key] = servers
			return true
		})
		if err != nil {
			return err
		}
	case host.File != nil:
		path := h.expand(host.File.Path)
		data, err := read(path)
		if err != nil {
			return err
		}
		text := strings.TrimRight(strip(string(data), host.File.Key), "\n")
		if text != "" {
			text += "\n\n"
		}
		text += fmt.Sprintf("[%s.%s]\ncommand = %q\nargs = [\"edge\"]\n", host.File.Key, entry, filepath.ToSlash(router))
		if err := write(path, []byte(text)); err != nil {
			return err
		}
	}
	if host.Hook == "" {
		return nil
	}
	return edit(h.expand(host.Hook), func(doc map[string]any) bool {
		hooks, _ := doc["hooks"].(map[string]any)
		if hooks == nil {
			hooks = map[string]any{}
		}
		groups, _ := hooks[hookEvent].([]any)
		command := fmt.Sprintf("%q%s", filepath.ToSlash(router), hookCommand)
		hooks[hookEvent] = append(unhook(groups), map[string]any{"hooks": []any{map[string]any{"type": "command", "command": command, "timeout": 5}}})
		doc["hooks"] = hooks
		return true
	})
}

func (h *Hosts) Remove(host Host) error {
	switch {
	case host.Command != nil && host.Command.Check != nil:
		if installed, _ := h.Installed(host); installed {
			if err := h.run(host.Command.Remove); err != nil {
				return err
			}
		}
	case host.Command != nil:
		_ = h.run(host.Command.Remove)
	case host.File != nil && host.File.Format == "json":
		if err := edit(h.expand(host.File.Path), func(doc map[string]any) bool {
			servers, ok := doc[host.File.Key].(map[string]any)
			if _, found := servers[entry]; ok && found {
				delete(servers, entry)
				return true
			}
			return false
		}); err != nil {
			return err
		}
	case host.File != nil:
		path := h.expand(host.File.Path)
		data, err := read(path)
		if err != nil || data == nil {
			return err
		}
		if err := write(path, []byte(strip(string(data), host.File.Key))); err != nil {
			return err
		}
	}
	if host.Hook == "" {
		return nil
	}
	return edit(h.expand(host.Hook), func(doc map[string]any) bool {
		hooks, _ := doc["hooks"].(map[string]any)
		groups, _ := hooks[hookEvent].([]any)
		kept := unhook(groups)
		if len(kept) == len(groups) {
			return false
		}
		if len(kept) > 0 {
			hooks[hookEvent] = kept
		} else {
			delete(hooks, hookEvent)
		}
		return true
	})
}

func (h *Hosts) Installed(host Host) (bool, error) {
	switch {
	case host.Command != nil && host.Command.Check != nil:
		return h.run(host.Command.Check) == nil, nil
	case host.File != nil && host.File.Format == "json":
		doc, err := load(h.expand(host.File.Path))
		servers, _ := doc[host.File.Key].(map[string]any)
		_, ok := servers[entry]
		return ok, err
	case host.File != nil:
		data, err := read(h.expand(host.File.Path))
		return strings.Contains(string(data), "["+host.File.Key+"."+entry+"]"), err
	}
	return false, nil
}

func (h *Hosts) Hooked(host Host) (bool, error) {
	if host.Hook == "" {
		return false, nil
	}
	doc, err := load(h.expand(host.Hook))
	hooks, _ := doc["hooks"].(map[string]any)
	groups, _ := hooks[hookEvent].([]any)
	return len(unhook(groups)) < len(groups), err
}

func (h *Hosts) expand(path string) string {
	if rest, ok := strings.CutPrefix(path, "~/"); ok {
		return filepath.Join(h.home, filepath.FromSlash(rest))
	}
	return path
}

func fill(argv []string, router string) []string {
	out := slices.Clone(argv)
	for i, arg := range out {
		out[i] = strings.ReplaceAll(arg, "{router}", router)
	}
	return out
}

func unhook(groups []any) []any {
	return slices.DeleteFunc(slices.Clone(groups), func(group any) bool {
		item, _ := group.(map[string]any)
		hooks, _ := item["hooks"].([]any)
		return slices.ContainsFunc(hooks, func(hook any) bool {
			command, _ := hook.(map[string]any)["command"].(string)
			return strings.HasSuffix(command, hookCommand) && strings.Contains(command, "router")
		})
	})
}

func strip(text, key string) string {
	header := "[" + key + "." + entry
	var kept []string
	skipping := false
	for _, line := range strings.Split(text, "\n") {
		if trimmed := strings.TrimSpace(line); strings.HasPrefix(trimmed, "[") {
			skipping = trimmed == header+"]" || strings.HasPrefix(trimmed, header+".")
		}
		if !skipping {
			kept = append(kept, line)
		}
	}
	return strings.Join(kept, "\n")
}

func load(path string) (map[string]any, error) {
	data, err := read(path)
	doc := map[string]any{}
	if err != nil || len(strings.TrimSpace(string(data))) == 0 {
		return doc, err
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("%s 不是有效的 JSON：%w", path, err)
	}
	return doc, nil
}

func edit(path string, change func(map[string]any) bool) error {
	doc, err := load(path)
	if err != nil || !change(doc) {
		return err
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	return write(path, append(data, '\n'))
}

func read(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	return data, err
}

func write(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}
