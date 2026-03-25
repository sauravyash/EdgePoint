package testutil

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/docker/docker/client"
	"github.com/edgepoint/edgepoint/internal/auth"
	"github.com/edgepoint/edgepoint/internal/db"
	"github.com/edgepoint/edgepoint/internal/db/sqlcdb"
	"github.com/edgepoint/edgepoint/internal/migrate"
	"github.com/edgepoint/edgepoint/internal/util"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

type SeedData struct {
	OrganizationID uuid.UUID
	ProjectID      uuid.UUID
	ProviderID     uuid.UUID
	RegionA        string
	RegionB        string
	APIKey         string
}

func StartPostgres(t *testing.T) (dbURL string, terminate func()) {
	t.Helper()
	ctx := context.Background()
	ctr, err := postgres.Run(ctx,
		"postgres:16-alpine",
		postgres.WithDatabase("edgepoint"),
		postgres.WithUsername("edgepoint"),
		postgres.WithPassword("edgepoint"),
	)
	if err != nil {
		t.Fatalf("start postgres: %v", err)
	}
	dsn, err := ctr.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		_ = ctr.Terminate(ctx)
		t.Fatalf("connection string: %v", err)
	}
	return dsn, func() { _ = ctr.Terminate(ctx) }
}

func NewPool(t *testing.T, dbURL string) *pgxpool.Pool {
	t.Helper()
	pool, err := db.NewPool(context.Background(), dbURL)
	if err != nil {
		t.Fatalf("new pool: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func Migrate(t *testing.T, dbURL string) {
	t.Helper()
	abs, err := filepath.Abs("migrations")
	if err != nil {
		t.Fatalf("abs migrations: %v", err)
	}
	if err := migrate.Up(dbURL, abs); err != nil {
		t.Fatalf("migrate up: %v", err)
	}
}

func SeedCore(t *testing.T, q *sqlcdb.Queries) SeedData {
	t.Helper()
	ctx := context.Background()
	org, err := q.CreateOrganization(ctx, "Test Org")
	if err != nil {
		t.Fatalf("org: %v", err)
	}
	proj, err := q.CreateProject(ctx, sqlcdb.CreateProjectParams{OrganizationID: org.ID, Name: "Test Project", Slug: "test-project"})
	if err != nil {
		t.Fatalf("project: %v", err)
	}
	provider, err := q.CreateProvider(ctx, sqlcdb.CreateProviderParams{Name: "Mock", Type: sqlcdb.ProviderTypeMock, Config: []byte(`{"mode":"test"}`), Enabled: true})
	if err != nil {
		t.Fatalf("provider: %v", err)
	}
	if _, err := q.CreateRegion(ctx, sqlcdb.CreateRegionParams{ProviderID: provider.ID, Slug: "local-a", DisplayName: "Local A"}); err != nil {
		t.Fatalf("region a: %v", err)
	}
	if _, err := q.CreateRegion(ctx, sqlcdb.CreateRegionParams{ProviderID: provider.ID, Slug: "local-b", DisplayName: "Local B"}); err != nil {
		t.Fatalf("region b: %v", err)
	}

	kid := uuid.New()
	plain, prefix, hash, err := auth.NewAPIKeyToken(kid)
	if err != nil {
		t.Fatalf("api key token: %v", err)
	}
	if _, err := q.CreateAPIKeyWithID(ctx, sqlcdb.CreateAPIKeyWithIDParams{ID: util.UUIDToPG(kid), ProjectID: proj.ID, Name: "test-key", KeyPrefix: prefix, KeyHash: hash}); err != nil {
		t.Fatalf("insert api key: %v", err)
	}
	return SeedData{OrganizationID: util.PGToUUID(org.ID), ProjectID: util.PGToUUID(proj.ID), ProviderID: util.PGToUUID(provider.ID), RegionA: "local-a", RegionB: "local-b", APIKey: plain}
}

func RequireDocker(t *testing.T) {
	t.Helper()
	cli, err := client.NewClientWithOpts(client.FromEnv)
	if err != nil {
		t.Skipf("docker client unavailable: %v", err)
		return
	}
	defer cli.Close()
	if _, err := cli.Ping(context.Background()); err != nil {
		t.Skipf("docker daemon unavailable: %v", err)
	}
}

func JSON(v string) []byte { return []byte(v) }

func Must[T any](t *testing.T, v T, err error) T {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	return v
}

func Ptr[T any](v T) *T { return &v }

func DumpErr(prefix string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", prefix, err)
}