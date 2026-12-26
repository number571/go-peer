package keybuilder

import (
	"bytes"
	"testing"

	"github.com/number571/go-peer/pkg/encoding"
)

const (
	tcKeySize = 32
	tcHash    = "42a8f42d2fd705fc44427c2d7b672b06e4b0caba06333afe00c7f50141033b6f"
)

func TestKeyBuilder(t *testing.T) {
	t.Parallel()

	var (
		pasw = []byte("hello, world!")
		salt = []byte("it's a salt!")
	)

	keyBuilder := NewKeyBuilder(HKDF).
		WithSalt(salt).
		WithIters(1 << 10)
	hash := keyBuilder.Build(pasw, tcKeySize)

	if encoding.HexEncode(hash) != tcHash {
		t.Fatal("hash is correct?")
	}

	keyBuilderX := NewKeyBuilder(HKDF).
		WithSalt(salt).
		WithIters(1 << 10)
	if !bytes.Equal(hash, keyBuilderX.Build(pasw, tcKeySize)) {
		t.Fatal("hash is not determined")
	}
}
