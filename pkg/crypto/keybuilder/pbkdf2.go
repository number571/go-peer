package keybuilder

import (
	"crypto/pbkdf2"
	"encoding/binary"
	"fmt"
	"hash"
)

var (
	_ IKDF = PBKDF2
)

func PBKDF2(h func() hash.Hash, secret, salt []byte, info string, iters, keyLength int) []byte {
	resultSalt := salt
	if info != "" {
		// add length for secure use salt+info with inline
		buf := make([]byte, 0, 4+len(salt)+len(info))
		buf = binary.BigEndian.AppendUint32(buf, uint32(len(salt))) //nolint:gosec
		buf = append(buf, salt...)
		buf = append(buf, info...)
		resultSalt = buf
	}
	result, err := pbkdf2.Key(
		h,
		string(secret),
		resultSalt,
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
