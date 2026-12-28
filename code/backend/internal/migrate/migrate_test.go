package migrate

import (
	"context"
	"os"
	"testing"
	"testing/fstest"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestListKeepsUpFilesInVersionOrder(t *testing.T) {
	files := fstest.MapFS{
		"20260102000000_b.up.sql":   {Data: []byte("SELECT 2;")},
		"20260101000000_a.up.sql":   {Data: []byte("SELECT 1;")},
		"20260101000000_a.down.sql": {Data: []byte("SELECT 0;")},
		"20260103000000_c.up.sql":   {Data: []byte("CREATE INDEX CONCURRENTLY i ON t (c);")},
	}
	got, err := List(files)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got[0].Version != "20260101000000_a" || got[2].Version != "20260103000000_c" {
		t.Fatalf("unexpected order or content: %+v", got)
	}
	if got[0].Concurrent || got[1].Concurrent || !got[2].Concurrent {
		t.Fatalf("only the CONCURRENTLY file runs outside a transaction: %+v", got)
	}
}

func TestUpIsANoOpTheSecondTime(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	files := fstest.MapFS{"20260101000000_probe.up.sql": {Data: []byte("SELECT 1;")}}
	if _, err := Up(ctx, pool, files); err != nil {
		t.Fatal(err)
	}
	ran, err := Up(ctx, pool, files)
	if err != nil {
		t.Fatal(err)
	}
	if len(ran) != 0 {
		t.Fatalf("second run applied %v", ran)
	}
}
