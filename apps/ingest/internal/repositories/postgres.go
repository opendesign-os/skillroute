package repositories

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"strings"

	embeddedpostgres "github.com/fergusstrange/embedded-postgres"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	locker "github.com/pressly/goose/v3/lock"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivermigrate"

	"github.com/opendesign-os/skillroute/apps/ingest/migrations"
)

const embeddedVersion = embeddedpostgres.V18

func Connect(ctx context.Context, url string) (*pgxpool.Pool, error) {
	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("数据库地址无效：%w", err)
	}
	config.MaxConns = max(config.MaxConns, 16)
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, err
	}
	if err := migrate(ctx, pool); err != nil {
		pool.Close()
		return nil, fmt.Errorf("迁移数据库失败：%w", err)
	}
	return pool, nil
}

func migrate(ctx context.Context, pool *pgxpool.Pool) error {
	sessions, err := locker.NewPostgresSessionLocker()
	if err != nil {
		return err
	}
	conn := stdlib.OpenDBFromPool(pool)
	defer conn.Close()
	provider, err := goose.NewProvider(goose.DialectPostgres, conn, migrations.Files, goose.WithSessionLocker(sessions))
	if err != nil {
		return err
	}
	if _, err := provider.Up(ctx); err != nil {
		return err
	}
	migrator, err := rivermigrate.New(riverpgxv5.New(pool), nil)
	if err != nil {
		return err
	}
	_, err = migrator.Migrate(ctx, rivermigrate.DirectionUp, nil)
	return err
}

func Embedded(ctx context.Context, dir string) (string, func() error, error) {
	data := filepath.Join(dir, "data")
	if version, err := os.ReadFile(filepath.Join(data, "PG_VERSION")); err == nil {
		major, _, _ := strings.Cut(string(embeddedVersion), ".")
		if found := strings.TrimSpace(string(version)); found != major {
			return "", nil, fmt.Errorf("%s 是 Postgres %s 的数据目录，内嵌的是 Postgres %s", data, found, major)
		}
	}
	port, err := freePort(ctx)
	if err != nil {
		return "", nil, err
	}
	server := embeddedpostgres.NewDatabase(embeddedpostgres.DefaultConfig().
		Version(embeddedVersion).
		Port(port).
		DataPath(data).
		RuntimePath(filepath.Join(dir, "runtime")).
		BinariesPath(filepath.Join(dir, "bin")).
		Locale("C").
		Encoding("UTF8").
		StartParameters(map[string]string{"max_connections": "300"}).
		Logger(io.Discard))
	if err := server.Start(); err != nil {
		return "", nil, fmt.Errorf("启动内嵌 Postgres 失败：%w", err)
	}
	return fmt.Sprintf("postgres://postgres:postgres@127.0.0.1:%d/postgres?sslmode=disable", port), server.Stop, nil
}

func freePort(ctx context.Context) (uint32, error) {
	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer listener.Close()
	address, err := netip.ParseAddrPort(listener.Addr().String())
	return uint32(address.Port()), err
}

func Duplicate(err error) bool {
	var e *pgconn.PgError
	return errors.As(err, &e) && e.Code == "23505"
}

func Missing(err error) bool {
	return errors.Is(err, pgx.ErrNoRows)
}
