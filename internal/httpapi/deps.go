package httpapi

import (
	"github.com/edgepoint/edgepoint/internal/db/sqlcdb"
	"github.com/edgepoint/edgepoint/internal/storage"
	"github.com/hibiken/asynq"
)

// Deps are shared HTTP handler dependencies.
type Deps struct {
	Q                *sqlcdb.Queries
	Asynq            *asynq.Client
	BootstrapToken   string
	Store            *storage.Client
	DefaultProjectID string
}
