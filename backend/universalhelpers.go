package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
)

func SessionIdCheck(ctx context.Context, session_id string) (int64, error) {
	var id int64
	temp1 := sha256.Sum256([]byte(session_id))
	temp2 := hex.EncodeToString(temp1[:])
	fault := pool.QueryRow(ctx, "SELECT user_id from sessions WHERE id = $1 AND expires_at > now()", temp2).Scan(&id)
	if fault != nil {
		return 0, fault
	}
	return id, nil
}
