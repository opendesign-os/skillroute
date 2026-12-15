package app

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"golang.org/x/oauth2"

	"github.com/opendesign-os/skillroute/clients/edge/internal/api"
	"github.com/opendesign-os/skillroute/clients/edge/internal/clients"
	"github.com/opendesign-os/skillroute/clients/edge/internal/domain"
	"github.com/opendesign-os/skillroute/clients/edge/internal/repositories"
	"github.com/opendesign-os/skillroute/clients/edge/internal/services"
	"github.com/opendesign-os/skillroute/packages/go/config"
	"github.com/opendesign-os/skillroute/packages/go/adapter"
)

const (
	version         = "0.1.0"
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
	Interactive bool          `yaml:"interactive"`
}

func Path() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "edge.yaml"
	}
	return filepath.Join(dir, "skillroute", "edge.yaml")
}

func Load(path string) (Config, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return Config{}, err
	}
	c := Config{Scopes: []string{"openid", "offline_access"}, Cache: filepath.Join(cache, "skillroute"), Timeout: 2 * time.Second, Interactive: true}
	if err := config.Load(path, &c); err != nil {
		return c, err
	}
	c.Server = strings.TrimSuffix(c.Server, "/")
	switch {
	case c.Server == "":
		return c, errors.New("server 必填：路由服务的地址")
	case c.Timeout <= 0:
		return c, errors.New("timeout 必须大于 0")
	}
	return c, nil
}

func Run(ctx context.Context, c Config, log *slog.Logger) error {
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	edge, err := Open(ctx, c, cmp.Or(os.Getenv(projectVariable), dir), log)
	if err != nil {
		return err
	}
	defer func() { _ = edge.Close() }()
	go edge.Watch(ctx, watchInterval)
	return adapter.NewServer(edge, version).Run(ctx, &mcp.StdioTransport{})
}

func Hook(ctx context.Context, c Config, in io.Reader, out io.Writer, log *slog.Logger) error {
	prompt, err := api.ReadPrompt(in)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, c.Timeout)
	defer cancel()
	edge, err := Open(ctx, c, prompt.Cwd, log)
	if err != nil {
		return err
	}
	defer func() { _ = edge.Close() }()
	return api.Hook(ctx, edge, prompt, out)
}

func Open(ctx context.Context, c Config, dir string, log *slog.Logger) (*services.Edge, error) {
	source, err := credentials(ctx, c)
	if err != nil {
		return nil, err
	}
	cache, err := repositories.NewCache(c.Cache, c.Server)
	if err != nil {
		return nil, err
	}
	data, err := clients.Rules(dir)
	if err != nil {
		return nil, err
	}
	rules, err := domain.ParseRules(data)
	if err != nil {
		return nil, err
	}
	return services.NewEdge(services.EdgeOptions{Remote: clients.NewRouter(c.Server, source), Cache: cache, Rules: rules, Platform: clients.Platform(), Interactive: c.Interactive, Log: log}), nil
}

func Login(ctx context.Context, c Config, open func(string) error) error {
	if c.Client == "" {
		return errors.New("client 必填：登录用的 OAuth 客户端 ID")
	}
	identity, err := clients.Discover(ctx, c.Server, c.Client, c.Scopes)
	if err != nil {
		return err
	}
	token, err := identity.Login(ctx, open)
	if err != nil {
		return err
	}
	return repositories.NewTokens(c.Server).Save(token)
}

func Logout(c Config) error {
	return repositories.NewTokens(c.Server).Delete()
}

func credentials(ctx context.Context, c Config) (oauth2.TokenSource, error) {
	if value := os.Getenv(tokenVariable); value != "" {
		return oauth2.StaticTokenSource(&oauth2.Token{AccessToken: value, TokenType: "Bearer"}), nil
	}
	tokens := repositories.NewTokens(c.Server)
	saved, err := tokens.Load()
	if err != nil {
		return nil, fmt.Errorf("读取系统钥匙串失败：%w", err)
	}
	if saved == nil {
		return nil, fmt.Errorf("还没有登录 %s：先运行 edge login", c.Server)
	}
	return &lazy{ctx: context.WithoutCancel(ctx), config: c, token: saved, tokens: tokens}, nil
}

type lazy struct {
	ctx    context.Context
	config Config
	token  *oauth2.Token
	tokens *repositories.Tokens
	mu     sync.Mutex
	source oauth2.TokenSource
}

func (l *lazy) Token() (*oauth2.Token, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.source != nil {
		return l.source.Token()
	}
	if l.token.RefreshToken == "" {
		if !l.token.Valid() {
			return nil, errors.New("登录已过期：重新运行 edge login")
		}
		return l.token, nil
	}
	identity, err := clients.Discover(l.ctx, l.config.Server, l.config.Client, l.config.Scopes)
	if err != nil {
		return nil, err
	}
	l.source = l.tokens.Keep(identity.Source(l.ctx, l.token), l.token.RefreshToken)
	return l.source.Token()
}

func Install(names []string, out io.Writer) error {
	edge, err := os.Executable()
	if err != nil {
		return err
	}
	hosts, targets, err := pick(names)
	if err != nil {
		return err
	}
	if len(targets) == 0 {
		return errors.New("没有找到已安装的宿主，用 edge install <宿主> 指定")
	}
	for _, host := range targets {
		if err := hosts.Install(host, edge); err != nil {
			return fmt.Errorf("%s：%w", host.Title, err)
		}
		if _, err := fmt.Fprintln(out, "已登记到", host.Title); err != nil {
			return err
		}
	}
	return nil
}

func Uninstall(names []string, out io.Writer) error {
	hosts, targets, err := pick(names)
	if err != nil {
		return err
	}
	for _, host := range targets {
		if err := hosts.Remove(host); err != nil {
			return fmt.Errorf("%s：%w", host.Title, err)
		}
		if _, err := fmt.Fprintln(out, "已从", host.Title, "移除"); err != nil {
			return err
		}
	}
	return nil
}

func Doctor(ctx context.Context, c Config, path string, out io.Writer) error {
	failed := 0
	report := func(name string, err error) {
		mark := "✓"
		if err != nil {
			mark, failed = "✗", failed+1
			name += "：" + err.Error()
		}
		_, _ = fmt.Fprintln(out, mark, name)
	}
	report("配置 "+path, nil)
	source, err := credentials(ctx, c)
	report("凭据", err)
	_, err = clients.NewRouter(c.Server, nil).Health(ctx)
	report("路由服务 "+c.Server, err)
	if source != nil {
		_, err = clients.NewRouter(c.Server, source).Commands(ctx)
		report("令牌", err)
	}
	report("Edge", probe(ctx, path))
	hosts, err := clients.NewHosts()
	if err != nil {
		report("宿主清单", err)
	} else {
		for _, host := range hosts.List() {
			if !hosts.Detected(host) {
				continue
			}
			installed, err := hosts.Installed(host)
			if err == nil && !installed {
				err = errors.New("还没有登记，运行 edge install " + host.Name)
			}
			report("宿主 "+host.Title, err)
			if host.Hook != "" {
				hooked, err := hosts.Hooked(host)
				if err == nil && !hooked {
					err = errors.New("还没有登记 hook，运行 edge install " + host.Name)
				}
				report("宿主 "+host.Title+" 的 hook", err)
			}
		}
	}
	if failed > 0 {
		return fmt.Errorf("有 %d 项没有通过", failed)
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
		return errors.New("启动的 Edge 没有提供 route 工具")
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
			return nil, nil, fmt.Errorf("不认识的宿主 %q，可选：claude-code、codex、cursor、gemini", name)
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
