package keybuilder

import (
	"crypto/pbkdf2"
	"crypto/sha512"
	"fmt"
	"hash"
)

var (
	_ IKDF = PBKDF2
)

func PBKDF2(h func() hash.Hash, secret, salt []byte, iters, keyLength int) []byte {
	result, err := pbkdf2.Key(
		sha512.New,
		string(secret),
		salt,
		iters,
		keyLength, //nolint:gosec
	)
	if err != nil {
		// if keyLength > 255 * size_in_bytes(sha512)
		// if GODEBUG=fips140=only & len(gPassword) < 14 byte
		panic(fmt.Sprintf("pbkdf2.build error: %s", err.Error())) //nolint:perfsprint
	}
	return result
}
