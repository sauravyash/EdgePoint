package auth

import (
	"context"
	"errors"

	"github.com/edgepoint/edgepoint/internal/db/sqlcdb"
	"github.com/edgepoint/edgepoint/internal/util"
	"github.com/google/uuid"
)

func AgentTokenPlain(execID uuid.UUID, secret string) string {
	return util.APIKeyToken(execID, secret)
}

func ParseAgentToken(token string) (uuid.UUID, string, error) {
	return util.ParseAPIKeyToken(token)
}

func VerifyAgent(ctx context.Context, q sqlcdb.Querier, execID uuid.UUID, bearer string) (sqlcdb.Execution, error) {
	tid, secret, err := ParseAgentToken(bearer)
	if err != nil {
		return sqlcdb.Execution{}, err
	}
	if tid != execID {
		return sqlcdb.Execution{}, errors.New("execution id mismatch")
	}
	ex, err := q.GetExecutionByID(ctx, util.UUIDToPG(execID))
	if err != nil {
		return sqlcdb.Execution{}, err
	}
	if !ex.AgentTokenHash.Valid {
		return sqlcdb.Execution{}, errors.New("agent not registered")
	}
	if err := CheckSecret(ex.AgentTokenHash.String, secret); err != nil {
		return sqlcdb.Execution{}, errors.New("invalid agent token")
	}
	return ex, nil
}

func NewAgentSecret() (plain string, hash string, err error) {
	secret := util.NewToken()
	h, err := HashSecret(secret)
	if err != nil {
		return "", "", err
	}
	return secret, h, nil
}
