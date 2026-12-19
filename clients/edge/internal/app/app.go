package app

import (
	"bufio"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"golang.org/x/oauth2"

	"github.com/opendesign-os/skillroute/clients/edge/internal/api"
	"github.com/opendesign-os/skillroute/clients/edge/internal/clients"
	"github.com/opendesign-os/skillroute/clients/edge/internal/clients/router"
	"github.com/opendesign-os/skillroute/clients/edge/internal/domain"
	"github.com/opendesign-os/skillroute/clients/edge/internal/repositories"
	"github.com/opendesign-os/skillroute/clients/edge/internal/services"
	"github.com/opendesign-os/skillroute/packages/go/adapter"
	"github.com/opendesign-os/skillroute/packages/go/config"
	"github.com/opendesign-os/skillroute/packages/go/ingest"
	"github.com/opendesign-os/skillroute/packages/go/protocol"
	"github.com/opendesign-os/skillroute/packages/go/telemetry"
)

const (
	service         = "skillroute-edge"
	version         = "0.1.0"
	folder          = "skillroute"
	tokenVariable   = "SKILLROUTE_TOKEN"
	projectVariable = "CLAUDE_PROJECT_DIR"
	watchInterval   = time.Minute
)

type Config struct {
	Server      string        `yaml:"server"`
	Client      string        `yaml:"client"`
	Scopes      []string      `yaml:"scopes"`
	Cache       string        `yaml:"cache"`
	Timeout     time.Duration `yaml:"timeout"`
	Credentials string        `yaml:"credentials"`
	Interactive bool          `yaml:"interactive"`
}

func Path() string {
	directory, err := os.UserConfigDir()
	if err != nil {
		return "edge.yaml"
	}
	return filepath.Join(directory, folder, "edge.yaml")
}

func Load(path string) (Config, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return Config{}, err
	}
	loaded := Config{Client: service, Scopes: []string{"openid", "offline_access", "skills:write"}, Cache: filepath.Join(cache, folder), Timeout: 2 * time.Second, Credentials: "keychain", Interactive: true}
	err = config.Load(path, &loaded)
	loaded.Server = strings.TrimSuffix(loaded.Server, "/")
	err = errors.Join(err, loaded.check())
	return loaded, err
}

func (c Config) check() error {
	var errs []error
	if address, err := config.URL("server", c.Server); err != nil {
		errs = append(errs, err)
	} else if c.Server != address.Scheme+"://"+address.Host {
		errs = append(errs, fmt.Errorf("server must be the skillroute origin without a path, such as https://skills.example.com: %q", c.Server))
	}
	if c.Client == "" {
		errs = append(errs, errors.New("client must not be empty"))
	}
	if c.Timeout <= 0 {
		errs = append(errs, errors.New("timeout must be greater than 0"))
	}
	if c.Credentials != "keychain" && c.Credentials != "file" {
		errs = append(errs, fmt.Errorf("credentials must be keychain or file, got %q", c.Credentials))
	}
	return errors.Join(errs...)
}

func (c Config) Router() string {
	return c.Server + "/api"
}

func (c Config) Resource() string {
	return c.Server + adapter.Endpoint
}

func Run(ctx context.Context, config Config, host string) error {
	directory, err := os.Getwd()
	if err != nil {
		return err
	}
	signals, err := telemetry.Start(ctx, service)
	if err != nil {
		return err
	}
	defer flush(signals)
	edge, err := Open(ctx, config, cmp.Or(os.Getenv(projectVariable), directory), host, signals.Log)
	if err != nil {
		return err
	}
	defer func() { _ = edge.Close() }()
	go edge.Watch(ctx, watchInterval)
	err = adapter.NewServer(edge, version, signals.Log).Run(ctx, &mcp.StdioTransport{})
	flushing, cancel := context.WithTimeout(context.WithoutCancel(ctx), config.Timeout)
	defer cancel()
	edge.Flush(flushing)
	return err
}

func Hook(ctx context.Context, config Config, host string, in io.Reader, out io.Writer) error {
	prompt, err := api.ReadPrompt(in)
	if err != nil {
		return err
	}
	signals, err := telemetry.Start(ctx, service)
	if err != nil {
		return err
	}
	defer flush(signals)
	ctx, cancel := context.WithTimeout(protocol.NewContext(ctx, host), config.Timeout)
	defer cancel()
	edge, err := Open(ctx, config, prompt.Directory, host, signals.Log)
	if err != nil {
		return err
	}
	defer func() { _ = edge.Close() }()
	return api.Hook(ctx, edge, prompt, out)
}

func flush(signals *telemetry.Telemetry) {
	if err := signals.Close(); err != nil {
		signals.Log.Warn("telemetry flush incomplete", "error", err)
	}
}

func Open(ctx context.Context, config Config, directory, host string, log *slog.Logger) (*services.Edge, error) {
	source, err := tokens(ctx, config)
	if err != nil {
		return nil, err
	}
	remote, err := router.New(config.Router(), source, agent(host))
	if err != nil {
		return nil, err
	}
	publisher, err := ingest.New(config.Server, source)
	if err != nil {
		return nil, err
	}
	cache, err := repositories.NewCache(repositories.CacheOptions{Directory: config.Cache, Server: config.Server})
	if err != nil {
		return nil, err
	}
	data, err := clients.Rules(directory)
	if err != nil {
		return nil, err
	}
	rules, err := domain.ParseRules(data)
	if err != nil {
		return nil, err
	}
	return services.NewEdge(services.EdgeOptions{Remote: remote, Publisher: publisher, Cache: cache, Rules: rules, Platform: clients.Platform(), Interactive: config.Interactive, Log: log}), nil
}

type LoginOptions struct {
	Device bool
	Key    bool
	Input  io.Reader
	Output io.Writer
}

func Login(ctx context.Context, config Config, options LoginOptions) error {
	credentials, err := account(config)
	if err != nil {
		return err
	}
	if options.Key {
		key, err := prompt(options.Input, options.Output)
		if err != nil {
			return err
		}
		return credentials.Store(ctx, key)
	}
	return credentials.Login(ctx, services.LoginOptions{
		Device: options.Device,
		Open: func(url string) error {
			if err := clients.Browse(url); err != nil {
				_, _ = fmt.Fprintln(options.Output, "Could not open a browser. To log in, visit:", url)
				return err
			}
			_, err := fmt.Fprintln(options.Output, "Continue in your browser. If it did not open, visit:", url)
			return err
		},
		Show: func(response *oauth2.DeviceAuthResponse) error {
			_, err := fmt.Fprintf(options.Output, "To log in, visit %s and enter the code %s\n", cmp.Or(response.VerificationURIComplete, response.VerificationURI), response.UserCode)
			return err
		},
	})
}

func prompt(in io.Reader, out io.Writer) (string, error) {
	if file, ok := in.(*os.File); ok {
		if info, err := file.Stat(); err == nil && info.Mode()&os.ModeCharDevice != 0 {
			_, _ = fmt.Fprint(out, "Paste the user API key and press Enter: ")
		}
	}
	line, err := bufio.NewReader(in).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}
	return strings.TrimSpace(line), nil
}

func Logout(ctx context.Context, config Config, out io.Writer) error {
	credentials, err := account(config)
	if err != nil {
		return err
	}
	err = credentials.Logout(ctx)
	if errors.Is(err, services.ErrRevoke) {
		_, _ = fmt.Fprintln(out, "Warning:", err)
		err = nil
	}
	return err
}

func account(config Config) (*services.Credentials, error) {
	directory, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	store := repositories.NewCredentials(repositories.CredentialOptions{Directory: filepath.Join(directory, folder), Store: config.Credentials, Server: config.Server})
	identity := clients.IdentityOptions{Server: config.Server, Resource: config.Resource(), Client: config.Client, Scopes: config.Scopes}
	return services.NewCredentials(services.CredentialOptions{Identity: identity, Store: store}), nil
}

func tokens(ctx context.Context, config Config) (oauth2.TokenSource, error) {
	if value := os.Getenv(tokenVariable); value != "" {
		return oauth2.StaticTokenSource(&oauth2.Token{AccessToken: value, TokenType: "Bearer"}), nil
	}
	credentials, err := account(config)
	if err != nil {
		return nil, err
	}
	return credentials.Source(ctx)
}

func Install(ctx context.Context, names []string, out io.Writer) error {
	edge, err := os.Executable()
	if err != nil {
		return err
	}
	hosts, targets, err := pick(names)
	if err != nil {
		return err
	}
	if len(targets) == 0 {
		return errors.New("no supported host found, name one with edge install <host>")
	}
	for _, host := range targets {
		if err := hosts.Install(ctx, host, edge); err != nil {
			return fmt.Errorf("%s: %w", host.Title, err)
		}
		if _, err := fmt.Fprintln(out, "Registered with", host.Title); err != nil {
			return err
		}
	}
	return nil
}

func Uninstall(ctx context.Context, path string, names []string, out io.Writer) error {
	hosts, targets, err := pick(names)
	if err != nil {
		return err
	}
	for _, host := range targets {
		if err := hosts.Remove(ctx, host); err != nil {
			return fmt.Errorf("%s: %w", host.Title, err)
		}
		if _, err := fmt.Fprintln(out, "Removed from", host.Title); err != nil {
			return err
		}
	}
	if len(names) > 0 {
		return nil
	}
	config, err := Load(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	cache, err := repositories.NewCache(repositories.CacheOptions{Directory: config.Cache, Server: config.Server})
	if err == nil {
		err = cache.Purge(ctx)
	}
	if err != nil {
		return fmt.Errorf("remove the cache of %s: %w", config.Server, err)
	}
	_, err = fmt.Fprintln(out, "Removed the cache of", config.Server)
	return err
}

func Doctor(ctx context.Context, config Config, path string, out io.Writer) error {
	failed := 0
	report := func(name string, err error) {
		mark := "✓"
		if err != nil {
			mark, failed = "✗", failed+1
			name += ": " + err.Error()
		}
		_, _ = fmt.Fprintln(out, mark, name)
	}
	report("config "+path, nil)
	source, err := tokens(ctx, config)
	report("credentials ("+config.Credentials+")", err)
	anonymous, err := router.New(config.Router(), nil, agent(""))
	if err == nil {
		_, err = anonymous.Health(ctx)
	}
	report("router "+config.Router(), err)
	if source != nil {
		authorized, err := router.New(config.Router(), source, agent(""))
		if err == nil {
			_, err = authorized.Commands(ctx)
		}
		report("token", err)
	}
	report("edge", probe(ctx, path))
	hosts, err := clients.NewHosts()
	if err != nil {
		report("host manifests", err)
	} else {
		for _, host := range hosts.List() {
			if !hosts.Detected(host) {
				continue
			}
			installed, err := hosts.Installed(ctx, host)
			if err == nil && !installed {
				err = errors.New("not registered, run edge install " + host.Name)
			}
			report("host "+host.Title, err)
			if host.Hook != nil {
				hooked, err := hosts.Hooked(host)
				if err == nil && !hooked {
					err = errors.New("hook not registered, run edge install " + host.Name)
				}
				report("hook of "+host.Title, err)
			}
		}
	}
	if failed > 0 {
		return fmt.Errorf("%d checks failed", failed)
	}
	return nil
}

func probe(ctx context.Context, path string) error {
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, executable, "serve", "--config", path)
	session, err := mcp.NewClient(&mcp.Implementation{Name: "edge-doctor", Version: "1"}, nil).Connect(ctx, &mcp.CommandTransport{Command: command}, nil)
	if err != nil {
		return err
	}
	defer func() { _ = session.Close() }()
	tools, err := session.ListTools(ctx, nil)
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(tools.Tools, func(tool *mcp.Tool) bool { return tool.Name == "route" }) {
		return errors.New("the started Edge offers no route tool")
	}
	return nil
}

func pick(names []string) (*clients.Hosts, []clients.Host, error) {
	hosts, err := clients.NewHosts()
	if err != nil {
		return nil, nil, err
	}
	var targets []clients.Host
	for _, name := range names {
		host, ok := hosts.Find(name)
		if !ok {
			return nil, nil, fmt.Errorf("unknown host %q, choose from %s", name, strings.Join(hosts.Names(), ", "))
		}
		targets = append(targets, host)
	}
	if len(names) == 0 {
		for _, host := range hosts.List() {
			if hosts.Detected(host) {
				targets = append(targets, host)
			}
		}
	}
	return hosts, targets, nil
}

func agent(host string) func(context.Context) string {
	return func(ctx context.Context) string {
		return strings.TrimSpace(cmp.Or(protocol.Harness(ctx), host) + " " + service + "/" + version)
	}
}
