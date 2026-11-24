package core

import (
	"crypto/rand"
	"math/big"
	"regexp"
)

// IDAlphabet excludes 0/o and 1/l/i.
const IDAlphabet = "23456789abcdefghjkmnpqrstuvwxyz"

// IDLength is the number of characters in an ID.
const IDLength = 4

// TaskFilename matches task files: <id>-<slug>.md.
var TaskFilename = regexp.MustCompile(`^[` + IDAlphabet + `]{4}-.+\.md$`)

// NewID returns a random ID. The caller regenerates on collision.
func NewID() string {
	b := make([]byte, IDLength)
	max := big.NewInt(int64(len(IDAlphabet)))
	for i := range b {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			panic(err) // crypto/rand does not fail on supported platforms
		}
		b[i] = IDAlphabet[n.Int64()]
	}
	return string(b)
}
