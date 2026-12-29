package keybuilder

import (
	"crypto/hkdf"
	"fmt"
	"hash"
)

var (
	_ IKDF = HKDF
)

func HKDF(h func() hash.Hash, secret, salt []byte, info string, _, keyLength int) []byte {
	result, err := hkdf.Key(
		h,
		secret,
		salt,
		info,
		keyLength, //nolint:gosec
	)
	if err != nil {
		panic(fmt.Sprintf("hkdf.build error: %s", err.Error())) //nolint:perfsprint
	}
	return result
}
