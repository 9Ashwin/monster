package id

import (
	"crypto/rand"
	"fmt"
	"math/big"
)

// RandomNumeric returns a cryptographically random decimal string of length
// size. It is safe for verification codes and other security-sensitive values,
// where math/rand would let an attacker predict the next code.
func RandomNumeric(size int) (string, error) {
	if size <= 0 {
		return "", fmt.Errorf("id: size must be positive, got %d", size)
	}

	digits := make([]byte, size)
	for i := range digits {
		n, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			return "", fmt.Errorf("id: read random source: %w", err)
		}
		digits[i] = byte('0' + n.Int64())
	}
	return string(digits), nil
}
