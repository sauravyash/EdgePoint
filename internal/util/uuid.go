package util

import (
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

func UUIDToPG(id uuid.UUID) pgtype.UUID {
	var out pgtype.UUID
	out.Bytes = [16]byte(id)
	out.Valid = true
	return out
}

func PGToUUID(id pgtype.UUID) uuid.UUID {
	if !id.Valid {
		return uuid.Nil
	}
	return uuid.UUID(id.Bytes)
}

func ParsePGUUID(s string) (pgtype.UUID, error) {
	u, err := uuid.Parse(s)
	if err != nil {
		return pgtype.UUID{}, err
	}
	return UUIDToPG(u), nil
}

func NewToken() string {
	return uuid.NewString() + uuid.NewString()
}

func Prefix(token string) string {
	if len(token) >= 12 {
		return token[:12]
	}
	return token
}

func APIKeyToken(id uuid.UUID, secret string) string {
	return id.String() + "." + secret
}

func ParseAPIKeyToken(token string) (uuid.UUID, string, error) {
	for i := 0; i < len(token); i++ {
		if token[i] == '.' {
			id, err := uuid.Parse(token[:i])
			if err != nil {
				return uuid.Nil, "", err
			}
			if i+1 >= len(token) {
				return uuid.Nil, "", errors.New("missing secret")
			}
			return id, token[i+1:], nil
		}
	}
	return uuid.Nil, "", errors.New("invalid token format")
}