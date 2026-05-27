package utils

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

func Hash(inputs ...string) string {
	joined := strings.Join(inputs, "|")
	h := sha256.New()
	h.Write([]byte(joined))
	return hex.EncodeToString(h.Sum(nil))
}
