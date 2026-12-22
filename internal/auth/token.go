package auth

import (
	"crypto/rand"
	"crypto/sha256"
)

// GenerateToken mints a cryptographically random bearer token and its SHA-256 digest.
// Only the digest should be stored in the database, the plaintext is returned once to the caller.
func GenerateToken() (plaintext string, hash []byte) {
	plaintext = rand.Text()
	sum := sha256.Sum256([]byte(plaintext))
	return plaintext, sum[:]
}

// HashToken returns the SHA-256 digest of a bearer token for database lookup.
func HashToken(plaintext string) []byte {
	sum := sha256.Sum256([]byte(plaintext))
	return sum[:]
}
