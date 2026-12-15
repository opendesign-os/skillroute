package clients

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/opendesign-os/skillroute/services/ingest/internal/domain"
	"github.com/opendesign-os/skillroute/packages/go/skill"
)

type Git struct {
	Protocols []string            `yaml:"protocols"`
	Timeout   time.Duration       `yaml:"timeout"`
	Limit     int64               `yaml:"limit"`
	Repos     map[string][]string `yaml:"repos"`
}

type Fetcher struct {
	Git
}

type object struct {
	path string
	id   string
}

const entryLimit = 10000

var refPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/-]*$`)

func NewFetcher(g Git) *Fetcher {
	if len(g.Protocols) == 0 {
		g.Protocols = []string{"https", "ssh"}
	}
	if g.Timeout <= 0 {
		g.Timeout = 5 * time.Minute
	}
	if g.Limit <= 0 {
		g.Limit = 256 << 20
	}
	return &Fetcher{Git: g}
}

func (f *Fetcher) Kind() string {
	return "git"
}

func (f *Fetcher) Timeout() time.Duration {
	return f.Git.Timeout
}

func (f *Fetcher) Locate(location domain.Location) (domain.Location, error) {
	for key := range location {
		if key != "repo" && key != "ref" && key != "path" {
			return nil, fmt.Errorf("git 来源只有 repo、ref、path，没有 %s", key)
		}
	}
	repo, ref := strings.TrimSpace(location["repo"]), location["ref"]
	if err := Check(repo); err != nil {
		return nil, err
	}
	if !refPattern.MatchString(ref) || strings.Contains(ref, "..") || strings.HasSuffix(ref, "/") || strings.HasSuffix(ref, ".lock") {
		return nil, fmt.Errorf("分支名无效：%q", ref)
	}
	dir := strings.Trim(location["path"], "/")
	if dir != "" {
		normalized, err := skill.CheckPath(dir, map[string]struct{}{})
		if err != nil {
			return nil, err
		}
		dir = normalized
	}
	return domain.Location{"repo": repo, "ref": ref, "path": dir}, nil
}

func (f *Fetcher) Allow(namespace string, location domain.Location) error {
	if err := Check(location["repo"]); err != nil {
		return err
	}
	key := Key(location["repo"])
	for prefix, repos := range f.Repos {
		if !skill.Covers(prefix, namespace) {
			continue
		}
		for _, allowed := range repos {
			if skill.Covers(Key(allowed), key) {
				return nil
			}
		}
	}
	return fmt.Errorf("仓库 %s 不在命名空间 %s 允许绑定的范围内，由平台在配置的 git.repos 里设置", location["repo"], namespace)
}

func Key(address string) string {
	host, path := split(address)
	path = strings.Trim(strings.TrimSuffix(strings.Trim(path, "/"), ".git"), "/")
	return strings.ToLower(strings.TrimSuffix(host+"/"+path, "/"))
}

func Check(address string) error {
	if address == "" || strings.HasPrefix(address, "-") || strings.ContainsFunc(address, func(r rune) bool { return r <= ' ' || r == 0x7f }) {
		return fmt.Errorf("仓库地址无效：%q", address)
	}
	if u, err := url.Parse(address); err == nil && u.Host != "" && u.User != nil {
		if _, secret := u.User.Password(); secret || u.Scheme != "ssh" {
			return fmt.Errorf("仓库地址不能带凭据：凭据由入库服务的 git 配置提供")
		}
	}
	_, path := split(address)
	decoded, err := url.PathUnescape(path)
	if err != nil || strings.Contains(decoded, `\`) || slices.ContainsFunc(strings.Split(decoded, "/"), func(part string) bool { return part == "." || part == ".." }) {
		return fmt.Errorf("仓库地址 %q 无效：路径里不能有 . 或 .. 段，也不能有反斜杠", address)
	}
	return nil
}

func split(address string) (string, string) {
	address = strings.TrimSpace(address)
	if u, err := url.Parse(address); err == nil && u.Host != "" {
		return u.Hostname(), u.Path
	}
	if at, rest, ok := strings.Cut(address, ":"); ok && !strings.Contains(at, "/") {
		return at[strings.LastIndex(at, "@")+1:], rest
	}
	host, path, _ := strings.Cut(address, "/")
	return host, path
}

func Name(repo, dir string) string {
	if dir != "" {
		return dir[strings.LastIndex(dir, "/")+1:]
	}
	name := strings.TrimSuffix(strings.TrimRight(repo, "/"), ".git")
	return name[strings.LastIndexAny(name, "/:")+1:]
}

func (f *Fetcher) Read(ctx context.Context, request domain.Request) (domain.Snapshot, error) {
	repo, ref, dir := request.Location["repo"], request.Location["ref"], request.Location["path"]
	commit, entries, err := f.fetch(ctx, repo, ref, dir)
	if err != nil {
		return domain.Snapshot{}, fmt.Errorf("拉取 %s 的 %s 失败：%w", repo, ref, err)
	}
	origin := domain.Origin{Kind: f.Kind(), Location: request.Location, Revision: commit, Path: dir}
	return domain.Snapshot{Origin: origin, Root: Name(repo, dir), Entries: entries}, nil
}

func (f *Fetcher) fetch(ctx context.Context, repo, ref, dir string) (string, []domain.Entry, error) {
	ctx, cancel := context.WithTimeout(ctx, f.Git.Timeout)
	defer cancel()
	tmp, err := os.MkdirTemp("", "ingest-git-*")
	if err != nil {
		return "", nil, err
	}
	defer remove(tmp)
	clone := append(f.config(), "clone", "--quiet", "--no-checkout", "--depth=1", "--single-branch", "--branch="+ref, "--filter=blob:none", "--", repo, tmp)
	if _, err := f.run(ctx, "", nil, clone...); err != nil {
		return "", nil, err
	}
	head, err := f.run(ctx, tmp, nil, "rev-parse", "HEAD")
	if err != nil {
		return "", nil, err
	}
	objects, err := f.list(ctx, tmp, dir)
	if err != nil {
		return "", nil, err
	}
	if err := f.prefetch(ctx, tmp, objects); err != nil {
		return "", nil, err
	}
	entries, err := f.read(ctx, tmp, objects)
	if err != nil {
		return "", nil, err
	}
	return strings.TrimSpace(string(head)), entries, nil
}

func (f *Fetcher) config() []string {
	args := []string{"-c", "protocol.allow=never", "-c", "app.fsmonitor=false"}
	for _, p := range f.Protocols {
		args = append(args, "-c", "protocol."+p+".allow=always")
	}
	return args
}

func (f *Fetcher) list(ctx context.Context, tmp, dir string) ([]object, error) {
	args := []string{"ls-tree", "-r", "-z", "--full-tree", "HEAD"}
	if dir != "" {
		args = append(args, "--", dir)
	}
	out, err := f.run(ctx, tmp, nil, args...)
	if err != nil {
		return nil, err
	}
	prefix := ""
	if dir != "" {
		prefix = dir + "/"
	}
	var objects []object
	for _, record := range bytes.Split(out, []byte{0}) {
		meta, path, ok := bytes.Cut(record, []byte{'\t'})
		if !ok {
			continue
		}
		fields := strings.Fields(string(meta))
		name := string(path)
		if len(fields) != 3 || !strings.HasPrefix(name, prefix) {
			continue
		}
		switch {
		case fields[0] == "120000":
			return nil, fmt.Errorf("不支持软链接：%s", name)
		case fields[1] == "commit":
			return nil, fmt.Errorf("不支持子模块：%s", name)
		case fields[1] != "blob":
			continue
		}
		objects = append(objects, object{path: strings.TrimPrefix(name, prefix), id: fields[2]})
		if len(objects) > entryLimit {
			return nil, fmt.Errorf("目录 %q 下超过 %d 个文件", dir, entryLimit)
		}
	}
	if len(objects) == 0 {
		return nil, fmt.Errorf("分支里没有目录 %q", dir)
	}
	return objects, nil
}

func (f *Fetcher) prefetch(ctx context.Context, tmp string, objects []object) error {
	out, err := f.run(ctx, tmp, ids(objects), "cat-file", "--batch-check")
	if err != nil {
		return err
	}
	var missing bytes.Buffer
	for _, line := range strings.Split(string(out), "\n") {
		if id, ok := strings.CutSuffix(line, " missing"); ok {
			missing.WriteString(id + "\n")
		}
	}
	if missing.Len() == 0 {
		return nil
	}
	fetch := append(f.config(), "-c", "fetch.negotiationAlgorithm=noop", "fetch", "--quiet", "--no-tags", "--no-write-fetch-head", "--recurse-submodules=no", "--filter=blob:none", "--stdin", "origin")
	command := f.command(ctx, tmp, fetch...)
	command.Stdin = &missing
	var stderr bytes.Buffer
	command.Stderr = &stderr
	if err := command.Start(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- command.Wait() }()
	packs := filepath.Join(tmp, ".git", "objects", "pack")
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	exceeded := false
	for {
		select {
		case err := <-done:
			switch {
			case exceeded:
				return fmt.Errorf("目录下的文件超过 %d MiB", f.Limit>>20)
			case err != nil:
				return fmt.Errorf("git fetch 失败：%s", strings.TrimSpace(stderr.String()+" "+err.Error()))
			}
			return nil
		case <-ticker.C:
			if !exceeded && packed(packs) > f.Limit {
				exceeded = true
				_ = command.Process.Kill()
			}
		}
	}
}

func packed(dir string) int64 {
	entries, _ := os.ReadDir(dir)
	var total int64
	for _, e := range entries {
		if info, err := e.Info(); err == nil {
			total += info.Size()
		}
	}
	return total
}

func (f *Fetcher) read(ctx context.Context, tmp string, objects []object) ([]domain.Entry, error) {
	command := f.command(ctx, tmp, "cat-file", "--batch")
	command.Stdin = ids(objects)
	stdout, err := command.StdoutPipe()
	if err != nil {
		return nil, err
	}
	var stderr bytes.Buffer
	command.Stderr = &stderr
	if err := command.Start(); err != nil {
		return nil, err
	}
	reader := bufio.NewReader(stdout)
	entries := make([]domain.Entry, 0, len(objects))
	var total int64
	for _, o := range objects {
		header, err := reader.ReadString('\n')
		if err != nil {
			_ = command.Wait()
			return nil, fmt.Errorf("读取 %s 失败：%w %s", o.path, err, stderr.String())
		}
		fields := strings.Fields(header)
		if len(fields) != 3 || fields[1] != "blob" {
			_ = command.Wait()
			return nil, fmt.Errorf("读取 %s 失败：%s", o.path, strings.TrimSpace(header))
		}
		size, _ := strconv.ParseInt(fields[2], 10, 64)
		if total += size; total > f.Limit {
			_ = command.Process.Kill()
			_ = command.Wait()
			return nil, fmt.Errorf("目录下的文件超过 %d MiB", f.Limit>>20)
		}
		data := make([]byte, size+1)
		if _, err := io.ReadFull(reader, data); err != nil {
			_ = command.Wait()
			return nil, fmt.Errorf("读取 %s 失败：%w", o.path, err)
		}
		entries = append(entries, domain.Entry{Path: o.path, Data: data[:size]})
	}
	if err := command.Wait(); err != nil {
		return nil, fmt.Errorf("git cat-file 失败：%w %s", err, stderr.String())
	}
	return entries, nil
}

func ids(objects []object) *bytes.Buffer {
	var b bytes.Buffer
	for _, o := range objects {
		b.WriteString(o.id + "\n")
	}
	return &b
}

func (f *Fetcher) command(ctx context.Context, dir string, args ...string) *exec.Cmd {
	command := exec.CommandContext(ctx, "git", args...)
	command.Dir = dir
	command.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "GIT_LITERAL_PATHSPECS=1", "GIT_NO_LAZY_FETCH=1")
	return command
}

func (f *Fetcher) run(ctx context.Context, dir string, stdin io.Reader, args ...string) ([]byte, error) {
	command := f.command(ctx, dir, args...)
	command.Stdin = stdin
	var stdout, stderr bytes.Buffer
	command.Stdout, command.Stderr = &stdout, &stderr
	if err := command.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, fmt.Errorf("git %s 超时", subcommand(args))
		}
		return nil, fmt.Errorf("git %s 失败：%s", subcommand(args), strings.TrimSpace(stderr.String()+" "+err.Error()))
	}
	return stdout.Bytes(), nil
}

func subcommand(args []string) string {
	for i := 0; i < len(args); i++ {
		if args[i] != "-c" {
			return args[i]
		}
		i++
	}
	return ""
}

func remove(dir string) {
	if root, err := os.OpenRoot(dir); err == nil {
		_ = fs.WalkDir(root.FS(), ".", func(path string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				_ = root.Chmod(path, 0o600)
			}
			return nil
		})
		_ = root.Close()
	}
	_ = os.RemoveAll(dir)
}
