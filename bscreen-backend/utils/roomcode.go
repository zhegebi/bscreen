// this file generates room codes shared by personal codes and
// randomly assigned room codes.
package utils

import (
	"crypto/rand"
	"math/big"
	"strconv"
)

const (
	// CodeLength is the number of digits in a room code.
	CodeLength = 8

	minCode   = 10000000
	codeRange = 90000000
)

// GenerateRoomCode returns a random 8-digit numeric room code.
// Callers are responsible for checking that the code is not already in use.
func GenerateRoomCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(codeRange))
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(minCode+n.Int64(), 10), nil
}
