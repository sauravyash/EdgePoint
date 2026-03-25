package auth

import (
	"context"
	"errors"

	"github.com/edgepoint/edgepoint/internal/db/sqlcdb"
	"github.com/edgepoint/edgepoint/internal/util"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

func HashSecret(secret string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(secret), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func CheckSecret(hash, secret string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(secret))
}

func VerifyAPIKey(ctx context.Context, q sqlcdb.Querier, token string) (sqlcdb.ApiKey, error) {
	id, secret, err := util.ParseAPIKeyToken(token)
	if err != nil {
		return sqlcdb.ApiKey{}, err
	}
	row, err := q.GetAPIKeyByID(ctx, util.UUIDToPG(id))
	if err != nil {
		return sqlcdb.ApiKey{}, err
	}
	if err := CheckSecret(row.KeyHash, secret); err != nil {
		return sqlcdb.ApiKey{}, errors.New("invalid api key")
	}
	return row, nil
}

func NewAPIKeyToken(id uuid.UUID) (string, string, string, error) {
	secret := util.NewToken()
	hash, err := HashSecret(secret)
	if err != nil {
		return "", "", "", err
	}
	plain := util.APIKeyToken(id, secret)
	return plain, util.Prefix(secret), hash, nil
}