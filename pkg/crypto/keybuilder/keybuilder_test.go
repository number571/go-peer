package keybuilder

import (
	"bytes"
	"math"
	"testing"

	"github.com/number571/go-peer/pkg/encoding"
)

const (
	tcKeySize = 32
)

func TestPanicHKDF(t *testing.T) {
	t.Parallel()

	defer func() {
		if r := recover(); r == nil {
			t.Fatal("nothing panics")
		}
	}()

	_ = NewKeyBuilder(HKDF).Build([]byte{}, math.MaxInt32)
}

func TestPanicPBKDF2(t *testing.T) {
	t.Parallel()

	defer func() {
		if r := recover(); r == nil {
			t.Fatal("nothing panics")
		}
	}()

	_ = NewKeyBuilder(PBKDF2).Build([]byte{}, 0)
}

func TestKeyBuilder(t *testing.T) {
	t.Parallel()

	testKeyBuilder(t, HKDF, "da38a16a279892e8846b58f8e7cbb7d885f0c1b6bc744e4afe563cce856e4f1f")
	testKeyBuilder(t, PBKDF2, "bb7fc42cd302567fcd382fc761893fa0c53bba2e4104badb090093368864fb78")
}

func testKeyBuilder(t *testing.T, f IKDF, h string) {
	var (
		pasw = []byte("hello, world!")
		salt = []byte("it's a salt!")
	)

	keyBuilder := NewKeyBuilder(f).
		WithInfo("_").
		WithSalt(salt).
		WithIters(1 << 10)
	hash := keyBuilder.Build(pasw, tcKeySize)

	if encoding.HexEncode(hash) != h {
		t.Fatal("hash is correct?")
	}

	keyBuilderX := NewKeyBuilder(f).
		WithInfo("_").
		WithSalt(salt).
		WithIters(1 << 10)
	if !bytes.Equal(hash, keyBuilderX.Build(pasw, tcKeySize)) {
		t.Fatal("hash is not determined")
	}
}
