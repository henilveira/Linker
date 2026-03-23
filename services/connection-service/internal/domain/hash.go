package domain

import (
	"crypto/sha256"
	"encoding/hex"

	"github.com/google/uuid"
)

// UniqueHash generates a deterministic deduplication hash for a connection
// between two users at an event. It sorts user IDs lexicographically to ensure
// the same hash regardless of which user initiates the connection.
func UniqueHash(userA, userB, eventID uuid.UUID) string {
	a, b := userA.String(), userB.String()
	if a > b {
		a, b = b, a
	}
	raw := a + ":" + b + ":" + eventID.String()
	hash := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(hash[:])
}

// CanonicalOrder returns the two user IDs in a deterministic order (lexicographically sorted).
func CanonicalOrder(userA, userB uuid.UUID) (uuid.UUID, uuid.UUID) {
	if userA.String() > userB.String() {
		return userB, userA
	}
	return userA, userB
}
