package tests

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"

	"github.com/opendesign-os/skillroute/apps/ingest/src/infrastructure/database"
)

var cluster struct {
	once    sync.Once
	address string
	stop    func() error
	dir     string
	err     error
	count   atomic.Int64
}

func TestMain(m *testing.M) {
	code := m.Run()
	if cluster.stop != nil {
		_ = cluster.stop()
		_ = os.RemoveAll(cluster.dir)
	}
	os.Exit(code)
}

func named(address, name string) string {
	u, _ := url.Parse(address)
	u.Path = "/" + name
	return u.String()
}

func admin(ctx context.Context, statement string) error {
	conn, err := pgx.Connect(ctx, cluster.address)
	if err != nil {
		return err
	}
	defer conn.Close(ctx)
	_, err = conn.Exec(ctx, statement)
	return err
}

func fresh(t *testing.T) *pgxpool.Pool {
	ctx := context.Background()
	cluster.once.Do(func() {
		if cluster.dir, cluster.err = os.MkdirTemp("", "ingest-test-*"); cluster.err != nil {
			return
		}
		if cluster.address, cluster.stop, cluster.err = database.Embedded(cluster.dir); cluster.err != nil {
			return
		}
		if cluster.err = admin(ctx, "CREATE DATABASE base"); cluster.err != nil {
			return
		}
		pool, err := database.Open(ctx, named(cluster.address, "base"))
		if err != nil {
			cluster.err = err
			return
		}
		pool.Close()
	})
	require.NoError(t, cluster.err)
	name := fmt.Sprintf("t%d", cluster.count.Add(1))
	require.NoError(t, admin(ctx, "CREATE DATABASE "+name+" TEMPLATE base"))
	config, err := pgxpool.ParseConfig(named(cluster.address, name))
	require.NoError(t, err)
	config.MaxConns = 12
	pool, err := pgxpool.NewWithConfig(ctx, config)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	return pool
}
