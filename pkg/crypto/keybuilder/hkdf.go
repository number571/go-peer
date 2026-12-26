package keybuilder

import (
	"crypto/hkdf"
	"crypto/sha512"
	"fmt"
	"hash"
)

var (
	_ IKDF = HKDF
)

func HKDF(h func() hash.Hash, secret, salt []byte, _, keyLength int) []byte {
	result, err := hkdf.Key(
		sha512.New,
		secret,
		salt,
		"",        // not used
		keyLength, //nolint:gosec
	)
	if err != nil {
		// if keyLength > 255 * size_in_bytes(sha512)
		// if GODEBUG=fips140=only & len(gPassword) < 14 byte
		panic(fmt.Sprintf("hkdf.build error: %s", err.Error())) //nolint:perfsprint
	}
	return result
}
