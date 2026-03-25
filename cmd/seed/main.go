package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/edgepoint/edgepoint/internal/auth"
	"github.com/edgepoint/edgepoint/internal/config"
	"github.com/edgepoint/edgepoint/internal/db"
	"github.com/edgepoint/edgepoint/internal/db/sqlcdb"
	"github.com/edgepoint/edgepoint/internal/migrate"
	"github.com/edgepoint/edgepoint/internal/util"
	"github.com/google/uuid"
)

func main() {
	cfg := config.Load()
	ctx := context.Background()

	if err := migrate.Up(cfg.DatabaseURL, cfg.MigrationsDir); err != nil {
		fmt.Fprintln(os.Stderr, "migrate:", err)
		os.Exit(1)
	}

	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer pool.Close()

	q := sqlcdb.New(pool)

	org, err := q.CreateOrganization(ctx, "Default Org")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	proj, err := q.CreateProject(ctx, sqlcdb.CreateProjectParams{
		OrganizationID: org.ID,
		Name:           "Default Project",
		Slug:           "default",
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	prov, err := q.CreateProvider(ctx, sqlcdb.CreateProviderParams{
		Name:    "Mock",
		Type:    sqlcdb.ProviderTypeMock,
		Config:  []byte(`{}`),
		Enabled: true,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	for _, reg := range []struct{ slug, name string }{
		{"local-a", "Local Region A"},
		{"local-b", "Local Region B"},
	} {
		if _, err := q.CreateRegion(ctx, sqlcdb.CreateRegionParams{
			ProviderID:  prov.ID,
			Slug:        reg.slug,
			DisplayName: reg.name,
		}); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}

	keyID := uuid.New()
	plain, prefix, hash, err := auth.NewAPIKeyToken(keyID)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if _, err := q.CreateAPIKeyWithID(ctx, sqlcdb.CreateAPIKeyWithIDParams{
		ID: util.UUIDToPG(keyID), ProjectID: proj.ID, Name: "seed", KeyPrefix: prefix, KeyHash: hash,
	}); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	out := map[string]string{
		"organization_id": util.PGToUUID(org.ID).String(),
		"project_id":      util.PGToUUID(proj.ID).String(),
		"api_key":         plain,
		"bootstrap_token": cfg.AgentBootstrapToken,
		"region_slugs":    "local-a,local-b",
	}
	b, _ := json.MarshalIndent(out, "", "  ")
	fmt.Println(string(b))
	fmt.Println("\nAdd to .env:")
	fmt.Printf("EDGEPOINT_DEFAULT_PROJECT_ID=%s\n", util.PGToUUID(proj.ID).String())
	fmt.Printf("EDGEPOINT_API_KEY=%s\n", plain)
}
