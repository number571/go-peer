package symmetric

import (
	"bytes" //nolint:gosec
	"testing"

	"github.com/number571/go-peer/pkg/encoding"
)

var (
	tgKey = []byte("it is a large key with 256 bits!")
)

func TestEncrypt(t *testing.T) {
	t.Parallel()

	testEncrypt(t, NewCipher)
}

func testEncrypt(t *testing.T, c func(pKey []byte) ICipher) {
	var (
		msg = []byte("hello, world!")
	)

	cipher := c(tgKey)

	emsg := cipher.EncryptBytes(msg)

	if bytes.Equal(msg, emsg) {
		t.Fatal("encrypted message = open message")
	}

	if !bytes.Equal(msg, cipher.DecryptBytes(emsg)) {
		t.Fatal("decrypted message is invalid")
	}

	if !bytes.Equal(cipher.DecryptBytes(emsg), cipher.DecryptBytes(emsg)) {
		t.Fatal("decrypted message is not determinated")
	}

	if dec := cipher.DecryptBytes([]byte{123}); dec != nil {
		t.Fatal("success decrypt message with len < iv size")
	}

	if !bytes.Equal(cipher.ToBytes(), tgKey) {
		t.Fatal("key bytes not equal")
	}
	if cipher.ToString() != encoding.HexEncode(tgKey) {
		t.Fatal("string key not equal")
	}
}
