package clients

import (
	"bufio"
	"bytes"
	"context"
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

	"go.opentelemetry.io/otel"
	semconv "go.opentelemetry.io/otel/semconv/v1.45.0"
	"go.opentelemetry.io/otel/trace"

	"github.com/opendesign-os/skillroute/packages/go/locale"
	"github.com/opendesign-os/skillroute/packages/go/skill"
	"github.com/opendesign-os/skillroute/packages/go/telemetry"
	"github.com/opendesign-os/skillroute/services/ingest/internal/domain"
)

var tracer = otel.Tracer("github.com/opendesign-os/skillroute/services/ingest/internal/clients")

type Git struct {
	Protocols []string            `yaml:"protocols"`
	Timeout   time.Duration       `yaml:"timeout"`
	Limit     int64               `yaml:"limit"`
	Interval  time.Duration       `yaml:"interval"`
	Repos     map[string][]string `yaml:"repos"`
}

type Fetcher struct {
	Git    Git
	Secret string
}

type object struct {
	path string
	id   string
}

var refPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/-]*$`)

func (f *Fetcher) Kind() string {
	return "git"
}

func (f *Fetcher) Timeout() time.Duration {
	return f.Git.Timeout
}

func (f *Fetcher) Locate(location domain.Location) (domain.Location, error) {
	for key := range location {
		if key != "repo" && key != "ref" && key != "path" {
			return nil, locale.Errorf("A git source has only repo, ref and path, not %s", key)
		}
	}
	address, branch := strings.TrimSpace(location["repo"]), location["ref"]
	if err := repository(address).check(); err != nil {
		return nil, err
	}
	if !refPattern.MatchString(branch) || strings.Contains(branch, "..") || strings.HasSuffix(branch, "/") || strings.HasSuffix(branch, ".lock") {
		return nil, locale.Errorf("Invalid branch name %q", branch)
	}
	directory := strings.Trim(location["path"], "/")
	if directory != "" {
		normalized, err := skill.CheckPath(directory)
		if err != nil {
			return nil, err
		}
		directory = normalized
	}
	return domain.Location{"repo": address, "ref": branch, "path": directory}, nil
}

func (f *Fetcher) Allow(namespace string, location domain.Location) error {
	requested := repository(location["repo"])
	if err := requested.check(); err != nil {
		return err
	}
	for prefix, allowed := range f.Git.Repos {
		if !skill.Covers(prefix, namespace) {
			continue
		}
		for _, address := range allowed {
			if skill.Covers(repository(address).key(), requested.key()) {
				return nil
			}
		}
	}
	return locale.Errorf("Repository %s may not be bound to namespace %s; the platform allows repositories in git.repos of the configuration", location["repo"], namespace)
}

type repository string

func (r repository) key() string {
	host, path := r.split()
	path = strings.Trim(strings.TrimSuffix(strings.Trim(path, "/"), ".git"), "/")
	return strings.ToLower(strings.TrimSuffix(host+"/"+path, "/"))
}

func (r repository) check() error {
	address := string(r)
	if address == "" || strings.HasPrefix(address, "-") || strings.ContainsFunc(address, func(character rune) bool { return character <= ' ' || character == 0x7f }) {
		return locale.Errorf("Invalid repository address %q", address)
	}
	if parsed, err := url.Parse(address); err == nil && parsed.Host != "" && parsed.User != nil {
		if _, secret := parsed.User.Password(); secret || parsed.Scheme != "ssh" {
			return locale.Errorf("A repository address must not carry credentials; the ingest service supplies them from its git configuration")
		}
	}
	_, path := r.split()
	decoded, err := url.PathUnescape(path)
	if err != nil || strings.Contains(decoded, `\`) || slices.ContainsFunc(strings.Split(decoded, "/"), func(part string) bool { return part == "." || part == ".." }) {
		return locale.Errorf("Invalid repository address %q: the path must not have . or .. segments or backslashes", address)
	}
	return nil
}

func (r repository) split() (string, string) {
	address := strings.TrimSpace(string(r))
	if parsed, err := url.Parse(address); err == nil && parsed.Host != "" {
		return parsed.Hostname(), parsed.Path
	}
	if at, rest, ok := strings.Cut(address, ":"); ok && !strings.Contains(at, "/") {
		return at[strings.LastIndex(at, "@")+1:], rest
	}
	host, path, _ := strings.Cut(address, "/")
	return host, path
}

func directory(location domain.Location) string {
	if path := location["path"]; path != "" {
		return path[strings.LastIndex(path, "/")+1:]
	}
	name := strings.TrimSuffix(strings.TrimRight(location["repo"], "/"), ".git")
	return name[strings.LastIndexAny(name, "/:")+1:]
}

func (f *Fetcher) Read(ctx context.Context, request domain.Request) (snapshot domain.Snapshot, err error) {
	location := request.Location
	address, branch := location["repo"], location["ref"]
	ctx, span := tracer.Start(ctx, "git fetch", trace.WithSpanKind(trace.SpanKindClient), trace.WithAttributes(semconv.VCSRepositoryURLFull(address), semconv.VCSRefHeadName(branch)))
	defer func() { telemetry.End(span, err) }()
	commit, entries, err := f.fetch(ctx, location)
	if err != nil {
		return domain.Snapshot{}, locale.Errorf("Failed to fetch %s at %s: %v", address, branch, err)
	}
	span.SetAttributes(semconv.VCSRefHeadRevision(commit))
	origin := domain.Origin{Kind: f.Kind(), Location: location, Revision: commit, Path: location["path"]}
	return domain.Snapshot{Origin: origin, Root: directory(location), Entries: entries}, nil
}

func (f *Fetcher) Revision(ctx context.Context, location domain.Location) (revision string, err error) {
	address, branch := location["repo"], location["ref"]
	ctx, span := tracer.Start(ctx, "git ls-remote", trace.WithSpanKind(trace.SpanKindClient), trace.WithAttributes(semconv.VCSRepositoryURLFull(address), semconv.VCSRefHeadName(branch)))
	defer func() { telemetry.End(span, err) }()
	ctx, cancel := context.WithTimeout(ctx, f.Git.Timeout)
	defer cancel()
	head := "refs/heads/" + branch
	out, err := f.run(ctx, "", nil, append(f.config(), "ls-remote", "--", address, head)...)
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(string(out), "\n") {
		if id, name, ok := strings.Cut(strings.TrimSpace(line), "\t"); ok && name == head {
			span.SetAttributes(semconv.VCSRefHeadRevision(id))
			return id, nil
		}
	}
	return "", locale.Errorf("Branch %s not found in %s", branch, address)
}

func (f *Fetcher) fetch(ctx context.Context, location domain.Location) (string, []domain.Entry, error) {
	ctx, cancel := context.WithTimeout(ctx, f.Git.Timeout)
	defer cancel()
	workspace, err := os.MkdirTemp("", "ingest-git-*")
	if err != nil {
		return "", nil, err
	}
	defer remove(workspace)
	clone := append(f.config(), "clone", "--quiet", "--no-checkout", "--depth=1", "--single-branch", "--branch="+location["ref"], "--filter=blob:none", "--", location["repo"], workspace)
	if _, err := f.run(ctx, "", nil, clone...); err != nil {
		return "", nil, err
	}
	head, err := f.run(ctx, workspace, nil, "rev-parse", "HEAD")
	if err != nil {
		return "", nil, err
	}
	objects, err := f.list(ctx, workspace, location)
	if err != nil {
		return "", nil, err
	}
	if err := f.prefetch(ctx, workspace, objects); err != nil {
		return "", nil, err
	}
	entries, err := f.read(ctx, workspace, objects)
	if err != nil {
		return "", nil, err
	}
	return strings.TrimSpace(string(head)), entries, nil
}

func (f *Fetcher) config() []string {
	args := []string{"-c", "protocol.allow=never", "-c", "app.fsmonitor=false"}
	for _, protocol := range f.Git.Protocols {
		args = append(args, "-c", "protocol."+protocol+".allow=always")
	}
	return args
}

func (f *Fetcher) list(ctx context.Context, workspace string, location domain.Location) ([]object, error) {
	directory := location["path"]
	args := []string{"ls-tree", "-r", "-z", "--full-tree", "HEAD"}
	if directory != "" {
		args = append(args, "--", directory)
	}
	out, err := f.run(ctx, workspace, nil, args...)
	if err != nil {
		return nil, err
	}
	prefix := ""
	if directory != "" {
		prefix = directory + "/"
	}
	var objects []object
	for _, record := range bytes.Split(out, []byte{0}) {
		header, path, ok := bytes.Cut(record, []byte{'\t'})
		if !ok {
			continue
		}
		fields := strings.Fields(string(header))
		name := string(path)
		relative, inside := strings.CutPrefix(name, prefix)
		switch {
		case len(fields) != 3 || !inside || domain.Ignored(relative):
			continue
		case fields[0] == "120000":
			return nil, locale.Errorf("Symbolic links are not supported: %s", name)
		case fields[1] == "commit":
			return nil, locale.Errorf("Submodules are not supported: %s", name)
		case fields[1] != "blob":
			continue
		}
		objects = append(objects, object{path: relative, id: fields[2]})
		if len(objects) > domain.ArchiveEntries {
			return nil, locale.Errorf("Directory %q has more than %d files", directory, domain.ArchiveEntries)
		}
	}
	if len(objects) == 0 {
		return nil, locale.Errorf("The branch has no directory %q", directory)
	}
	return objects, nil
}

func (f *Fetcher) prefetch(ctx context.Context, workspace string, objects []object) error {
	out, err := f.run(ctx, workspace, ids(objects), "cat-file", "--batch-check")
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
	command := f.command(ctx, workspace, fetch...)
	command.Stdin = &missing
	var stderr bytes.Buffer
	command.Stderr = &stderr
	if err := command.Start(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- command.Wait() }()
	packs := filepath.Join(workspace, ".git", "objects", "pack")
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	exceeded := false
	for {
		select {
		case err := <-done:
			switch {
			case exceeded:
				return locale.Errorf("Files under the directory exceed %d MiB", f.Git.Limit>>20)
			case err != nil:
				return locale.Errorf("git fetch failed: %s", strings.TrimSpace(stderr.String()+" "+err.Error()))
			}
			return nil
		case <-ticker.C:
			if !exceeded && packed(packs) > f.Git.Limit {
				exceeded = true
				_ = command.Process.Kill()
			}
		}
	}
}

func packed(directory string) int64 {
	entries, _ := os.ReadDir(directory)
	var total int64
	for _, entry := range entries {
		if metadata, err := entry.Info(); err == nil {
			total += metadata.Size()
		}
	}
	return total
}

func (f *Fetcher) read(ctx context.Context, workspace string, objects []object) ([]domain.Entry, error) {
	command := f.command(ctx, workspace, "cat-file", "--batch")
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
	for _, blob := range objects {
		header, err := reader.ReadString('\n')
		if err != nil {
			_ = command.Wait()
			return nil, locale.Errorf("Failed to read %s: %v %s", blob.path, err, stderr.String())
		}
		fields := strings.Fields(header)
		if len(fields) != 3 || fields[1] != "blob" {
			_ = command.Wait()
			return nil, locale.Errorf("Failed to read %s: %s", blob.path, strings.TrimSpace(header))
		}
		size, _ := strconv.ParseInt(fields[2], 10, 64)
		if total += size; total > domain.ArchiveLimit {
			_ = command.Process.Kill()
			_ = command.Wait()
			return nil, locale.Errorf("Files under the directory exceed %d MiB", domain.ArchiveLimit>>20)
		}
		data := make([]byte, size+1)
		if _, err := io.ReadFull(reader, data); err != nil {
			_ = command.Wait()
			return nil, locale.Errorf("Failed to read %s: %v", blob.path, err)
		}
		entries = append(entries, domain.Entry{Path: blob.path, Data: data[:size]})
	}
	if err := command.Wait(); err != nil {
		return nil, locale.Errorf("git cat-file failed: %v %s", err, stderr.String())
	}
	return entries, nil
}

func ids(objects []object) *bytes.Buffer {
	var buffer bytes.Buffer
	for _, blob := range objects {
		buffer.WriteString(blob.id + "\n")
	}
	return &buffer
}

func (f *Fetcher) command(ctx context.Context, directory string, args ...string) *exec.Cmd {
	command := exec.CommandContext(ctx, "git", args...)
	command.Dir = directory
	command.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "GIT_LITERAL_PATHSPECS=1", "GIT_NO_LAZY_FETCH=1")
	return command
}

func (f *Fetcher) run(ctx context.Context, directory string, stdin io.Reader, args ...string) ([]byte, error) {
	command := f.command(ctx, directory, args...)
	command.Stdin = stdin
	var stdout, stderr bytes.Buffer
	command.Stdout, command.Stderr = &stdout, &stderr
	if err := command.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, locale.Errorf("git %s timed out", subcommand(args))
		}
		return nil, locale.Errorf("git %s failed: %s", subcommand(args), strings.TrimSpace(stderr.String()+" "+err.Error()))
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

func remove(directory string) {
	if root, err := os.OpenRoot(directory); err == nil {
		_ = fs.WalkDir(root.FS(), ".", func(path string, entry fs.DirEntry, err error) error {
			if err == nil && !entry.IsDir() {
				_ = root.Chmod(path, 0o600)
			}
			return nil
		})
		_ = root.Close()
	}
	_ = os.RemoveAll(directory)
}
