package shortlink

import (
	"crypto/rand"
	"math/big"
	"strings"
)

const (
	// alphabet has no vowel, so a drawn code spells no word, and none of the
	// letters and numbers read one for another (0 and o, 1 and l).
	alphabet = "bcdfghjkmnpqrstvwxz23456789"
	// CodeLen is the length of a code: more than 14 million of them. A longer
	// one is drawn when several in a row are taken.
	CodeLen = 5
	// draws is how many codes are drawn before Issue gives up, one character
	// longer after every few.
	draws       = 24
	drawsPerLen = 8
)

// newCode draws a code. Codes in order would tell how many links there are and
// let anybody walk through them.
func newCode(length int) (string, error) {
	b := make([]byte, length)
	for i := range b {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
		if err != nil {
			return "", err
		}
		b[i] = alphabet[n.Int64()]
	}
	return string(b), nil
}

// clean is a code as it is stored: lower case, because a telephone's keyboard
// begins with a capital, and without what a sentence leaves at the end. It is
// empty for what cannot be a code.
func clean(code string) string {
	code = strings.ToLower(strings.TrimRight(strings.TrimSpace(code), "/.,;:!?)"))
	if len(code) < CodeLen || len(code) > maxCodeLen || strings.Trim(code, alphabet) != "" {
		return ""
	}
	return code
}
