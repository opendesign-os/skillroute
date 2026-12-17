package clients

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/tailscale/hujson"
	"go.yaml.in/yaml/v3"

	"github.com/opendesign-os/skillroute/packages/go/disk"
)

const (
	entry       = "skillroute"
	hookCommand = " hook prompt"
)

//go:embed hosts/*.yaml
var manifests embed.FS

var escaper = strings.NewReplacer("~", "~0", "/", "~1")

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
		Path string `yaml:"path"`
		Key  string `yaml:"key"`
	} `yaml:"file"`
	Hook *struct {
		Path    string `yaml:"path"`
		Event   string `yaml:"event"`
		Matcher string `yaml:"matcher"`
		Timeout int    `yaml:"timeout"`
	} `yaml:"hook"`
}

type Hosts struct {
	home string
	run  func(ctx context.Context, command []string) error
	look func(name string) bool
	list []Host
}

func NewHosts() (*Hosts, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	run := func(ctx context.Context, command []string) error {
		output, err := exec.CommandContext(ctx, command[0], command[1:]...).CombinedOutput()
		if err != nil {
			return fmt.Errorf("%s: %w %s", strings.Join(command, " "), err, strings.TrimSpace(string(output)))
		}
		return nil
	}
	look := func(name string) bool {
		_, err := exec.LookPath(name)
		return err == nil
	}
	return OpenHosts(home, run, look)
}

func OpenHosts(home string, run func(context.Context, []string) error, look func(string) bool) (*Hosts, error) {
	hosts := &Hosts{home: home, run: run, look: look}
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
		decoder := yaml.NewDecoder(bytes.NewReader(data))
		decoder.KnownFields(true)
		if err := decoder.Decode(&host); err != nil {
			return nil, fmt.Errorf("invalid host manifest %s: %w", file, err)
		}
		hosts.list = append(hosts.list, host)
	}
	return hosts, nil
}

func (h *Hosts) List() []Host {
	return h.list
}

func (h *Hosts) Names() []string {
	names := make([]string, len(h.list))
	for i, host := range h.list {
		names[i] = host.Name
	}
	return names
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

func (h *Hosts) Install(ctx context.Context, host Host, edge string) error {
	if err := h.register(ctx, host, edge); err != nil {
		return err
	}
	if host.Hook == nil {
		return nil
	}
	return h.hook(host, edge)
}

func (h *Hosts) Remove(ctx context.Context, host Host) error {
	if err := h.unregister(ctx, host); err != nil {
		return err
	}
	if host.Hook == nil {
		return nil
	}
	return h.unhook(host)
}

func (h *Hosts) Installed(ctx context.Context, host Host) (bool, error) {
	switch {
	case host.Command != nil && host.Command.Check != nil:
		return h.run(ctx, host.Command.Check) == nil, nil
	case host.File != nil:
		document, err := open(h.expand(host.File.Path))
		if err != nil {
			return false, err
		}
		return document.has(pointer(host.File.Key, entry)), nil
	}
	return false, nil
}

func (h *Hosts) Hooked(host Host) (bool, error) {
	if host.Hook == nil {
		return false, nil
	}
	document, err := open(h.expand(host.Hook.Path))
	if err != nil {
		return false, err
	}
	ours, _, err := document.hooks(host.Hook.Event)
	return len(ours) > 0, err
}

func (h *Hosts) register(ctx context.Context, host Host, edge string) error {
	switch {
	case host.Command != nil:
		if err := h.unregister(ctx, host); err != nil {
			return err
		}
		return h.run(ctx, fill(host.Command.Install, edge, host.Name))
	case host.File != nil:
		document, err := open(h.expand(host.File.Path))
		if err != nil {
			return err
		}
		value := server{Command: filepath.ToSlash(edge), Arguments: []string{"serve", "--host", host.Name}}
		if document.has(pointer(host.File.Key)) {
			return document.patch([]operation{{Action: "add", Path: pointer(host.File.Key, entry), Value: value}})
		}
		return document.patch([]operation{{Action: "add", Path: pointer(host.File.Key), Value: map[string]server{entry: value}}})
	}
	return nil
}

func (h *Hosts) unregister(ctx context.Context, host Host) error {
	switch {
	case host.Command != nil:
		if installed, _ := h.Installed(ctx, host); installed {
			return h.run(ctx, host.Command.Remove)
		}
	case host.File != nil:
		document, err := open(h.expand(host.File.Path))
		if err != nil || !document.has(pointer(host.File.Key, entry)) {
			return err
		}
		return document.patch([]operation{{Action: "remove", Path: pointer(host.File.Key, entry)}})
	}
	return nil
}

func (h *Hosts) hook(host Host, edge string) error {
	document, err := open(h.expand(host.Hook.Path))
	if err != nil {
		return err
	}
	ours, _, err := document.hooks(host.Hook.Event)
	if err != nil {
		return err
	}
	command := fmt.Sprintf("%s%s --host %s", quote(filepath.ToSlash(edge)), hookCommand, host.Name)
	added := group{Matcher: host.Hook.Matcher, Hooks: []hook{{Type: "command", Command: command, Timeout: host.Hook.Timeout}}}
	operations := removals(host.Hook.Event, ours)
	switch {
	case !document.has(pointer("hooks")):
		operations = append(operations, operation{Action: "add", Path: pointer("hooks"), Value: map[string][]group{host.Hook.Event: {added}}})
	case !document.has(pointer("hooks", host.Hook.Event)):
		operations = append(operations, operation{Action: "add", Path: pointer("hooks", host.Hook.Event), Value: []group{added}})
	default:
		operations = append(operations, operation{Action: "add", Path: pointer("hooks", host.Hook.Event, "-"), Value: added})
	}
	return document.patch(operations)
}

func (h *Hosts) unhook(host Host) error {
	document, err := open(h.expand(host.Hook.Path))
	if err != nil {
		return err
	}
	ours, total, err := document.hooks(host.Hook.Event)
	if err != nil || len(ours) == 0 {
		return err
	}
	operations := removals(host.Hook.Event, ours)
	if len(ours) == total {
		var events map[string]json.RawMessage
		if err := document.decode(pointer("hooks"), &events); err != nil {
			return err
		}
		operations = []operation{{Action: "remove", Path: pointer("hooks", host.Hook.Event)}}
		if len(events) == 1 {
			operations = []operation{{Action: "remove", Path: pointer("hooks")}}
		}
	}
	return document.patch(operations)
}

func (h *Hosts) expand(path string) string {
	if rest, ok := strings.CutPrefix(path, "~/"); ok {
		return filepath.Join(h.home, filepath.FromSlash(rest))
	}
	return path
}

type server struct {
	Command   string   `json:"command"`
	Arguments []string `json:"args"`
}

type group struct {
	Matcher string `json:"matcher,omitempty"`
	Hooks   []hook `json:"hooks"`
}

type hook struct {
	Type    string `json:"type"`
	Command string `json:"command"`
	Timeout int    `json:"timeout"`
}

type operation struct {
	Action string `json:"op"`
	Path   string `json:"path"`
	Value  any    `json:"value,omitempty"`
}

type document struct {
	path  string
	value hujson.Value
	fresh bool
}

func open(path string) (*document, error) {
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	fresh := len(bytes.TrimSpace(data)) == 0
	if fresh {
		data = []byte("{}")
	}
	value, err := hujson.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("%s is not valid JSON: %w", path, err)
	}
	return &document{path: path, value: value, fresh: fresh}, nil
}

func (d *document) has(pointer string) bool {
	return d.value.Find(pointer) != nil
}

func (d *document) decode(pointer string, target any) error {
	found := d.value.Find(pointer)
	if found == nil {
		return nil
	}
	standard := found.Clone()
	standard.Standardize()
	if err := json.Unmarshal(standard.Pack(), target); err != nil {
		return fmt.Errorf("%s in %s is not valid: %w", pointer, d.path, err)
	}
	return nil
}

func (d *document) hooks(event string) ([]int, int, error) {
	var groups []struct {
		Hooks []struct {
			Command string `json:"command"`
		} `json:"hooks"`
	}
	if err := d.decode(pointer("hooks", event), &groups); err != nil {
		return nil, 0, err
	}
	var ours []int
	for i, registered := range groups {
		for _, item := range registered.Hooks {
			if strings.Contains(item.Command, hookCommand) && strings.Contains(item.Command, "edge") {
				ours = append(ours, i)
				break
			}
		}
	}
	return ours, len(groups), nil
}

func (d *document) patch(operations []operation) error {
	var patch bytes.Buffer
	encoder := json.NewEncoder(&patch)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(operations); err != nil {
		return err
	}
	if err := d.value.Patch(patch.Bytes()); err != nil {
		return fmt.Errorf("edit %s: %w", d.path, err)
	}
	data := d.value.Pack()
	if d.fresh {
		var indented bytes.Buffer
		if err := json.Indent(&indented, data, "", "  "); err != nil {
			return err
		}
		data = append(indented.Bytes(), '\n')
	}
	target := d.path
	if resolved, err := filepath.EvalSymlinks(d.path); err == nil {
		target = resolved
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		return err
	}
	return disk.Write(target, data, 0o600)
}

func removals(event string, indexes []int) []operation {
	operations := make([]operation, 0, len(indexes)+1)
	for _, i := range slices.Backward(indexes) {
		operations = append(operations, operation{Action: "remove", Path: pointer("hooks", event, strconv.Itoa(i))})
	}
	return operations
}

func pointer(names ...string) string {
	var builder strings.Builder
	for _, name := range names {
		builder.WriteString("/" + escaper.Replace(name))
	}
	return builder.String()
}

func quote(path string) string {
	if strings.ContainsAny(path, " \t\"'$`&;()") {
		return strconv.Quote(path)
	}
	return path
}

func fill(command []string, edge, host string) []string {
	out := slices.Clone(command)
	for i, argument := range out {
		out[i] = strings.NewReplacer("{edge}", edge, "{host}", host).Replace(argument)
	}
	return out
}
