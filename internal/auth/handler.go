// Package auth implements the verified Redis decision flow recovered from authapi.
package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
)

var ErrKeyNotFound = errors.New("redis key not found")

// RedisReader is satisfied by an adapter around go-redis StringCmd/IntCmd.
// The legacy binary reads command Val() values for EXISTS and SCARD and
// consequently ignores their command errors; this interface preserves that.
type AccountPolicy interface {
	Allows(ctx context.Context, username string) (bool, error)
}

// Authenticate enforces the authoritative panel policy before consulting Redis.
// A policy read failure is fail-closed to prevent stale Redis credentials from
// bypassing a blocked or exhausted account.
func AuthenticateWithPolicy(ctx context.Context, db RedisReader, policy AccountPolicy, username, password string) (int, string) {
	if policy == nil {
		return http.StatusInternalServerError, "Internal Server Error"
	}
	allowed, err := policy.Allows(ctx, username)
	if err != nil || !allowed {
		return http.StatusUnauthorized, fmt.Sprintf("Error . Sorry: %s", username)
	}
	return Authenticate(ctx, db, username, password)
}

type RedisReader interface {
	Get(ctx context.Context, key string) (string, error)
	Exists(ctx context.Context, key string) int64
	SCard(ctx context.Context, key string) int64
}

// Authenticate reproduces the decision sequence used by the deployed handler.
// It returns a status and body; HTTP response formatting is kept separate so
// the same logic can be exhaustively tested without Redis or a live server.
func Authenticate(ctx context.Context, db RedisReader, username, password string) (int, string) {
	if db == nil {
		return http.StatusInternalServerError, "Internal Server Error"
	}
	storedPassword, err := db.Get(ctx, "user-radius:"+username)
	if err != nil {
		// The deployed handler treats Redis nil/missing as an error here;
		// it does not compare an empty stored password with the request.
		return http.StatusInternalServerError, "Internal Server Error"
	}
	if storedPassword != password {
		return http.StatusUnauthorized, fmt.Sprintf("Error . Sorry: %s", username)
	}

	if _, err = db.Get(ctx, "user:"+username); err != nil {
		if errors.Is(err, ErrKeyNotFound) {
			return http.StatusUnauthorized, fmt.Sprintf("Error . Sorry: %s", username)
		}
		return http.StatusInternalServerError, "Internal Server Error"
	}

	if db.Exists(ctx, "on-id:"+username) != 1 {
		return http.StatusOK, "success . IS welcome: " + username
	}
	memberCount := db.SCard(ctx, "on-id:"+username)
	limitText, err := db.Get(ctx, "user-dup:"+username)
	if err != nil {
		if errors.Is(err, ErrKeyNotFound) {
			return http.StatusInternalServerError, "Duplication limit key not found for user:" + username
		}
		return http.StatusInternalServerError, "Internal Server Error"
	}
	limit, err := strconv.ParseInt(limitText, 10, 64)
	if err != nil {
		return http.StatusInternalServerError, "Error parsing duplication limit:"
	}
	if limit > memberCount {
		return http.StatusOK, "success . IS welcome: " + username
	}
	return http.StatusUnauthorized, fmt.Sprintf("Error . Sorry: %s", username)
}
