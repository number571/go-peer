package validator

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"testing"

	"github.com/number571/go-peer/pkg/crypto/hashing"
	"github.com/number571/go-peer/pkg/crypto/random"
)

func TestBitRandomness(t *testing.T) {
	t.Parallel()

	rawRandomKey := random.NewRandom().GetBytes(32)
	hashedKey := hashing.NewHasher([]byte("0f2i392dj239d09wujdi2d923fu09eu2")).ToBytes()

	tests := []struct {
		name   string
		data   []byte
		result bool
	}{
		// --- Invalid data ---
		{
			name:   "nil slice",
			data:   nil,
			result: false,
		},
		{
			name:   "empty slice",
			data:   []byte{},
			result: false,
		},
		{
			name:   "all zeros (32 bytes)",
			data:   make([]byte, 32),
			result: false,
		},
		{
			name:   "all ones 0xFF (32 bytes)",
			data:   bytes.Repeat([]byte{0xFF}, 32),
			result: false,
		},
		{
			name:   "alternating bits 0xAA (10101010)",
			data:   bytes.Repeat([]byte{0xAA}, 32),
			result: false,
		},
		{
			name:   "alternating bits 0x55 (01010101)",
			data:   bytes.Repeat([]byte{0x55}, 32),
			result: false,
		},
		{
			name:   "half zeros half ones (0x00...FF)",
			data:   append(make([]byte, 16), bytes.Repeat([]byte{0xFF}, 16)...),
			result: false,
		},
		{
			name:   "sequential bytes (0x00..0x1F)",
			data:   []byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31},
			result: false,
		},
		{
			name:   "ascii passphrase",
			data:   []byte("hello, world! some string as key"),
			result: false,
		},
		{
			name:   "ascii random chars",
			data:   []byte("0f2i392dj239d09wujdi2d923fu09eu2"),
			result: false,
		},
		{
			name:   "hex encoded key (passed as raw ascii bytes instead of decoded)",
			data:   []byte(hex.EncodeToString(rawRandomKey[:16])), // 32 ASCII-байта
			result: false,
		},
		{
			name:   "base64 encoded key (passed as raw ascii bytes instead of decoded)",
			data:   []byte(base64.StdEncoding.EncodeToString(rawRandomKey))[:32], // 32 ASCII-байта
			result: false,
		},

		// --- Valid data ---
		{
			name:   "sha256 hash bytes",
			data:   hashedKey,
			result: true,
		},
		{
			name:   "crypto/rand 32 bytes",
			data:   rawRandomKey,
			result: true,
		},
		{
			name:   "crypto/rand 64 bytes",
			data:   random.NewRandom().GetBytes(64),
			result: true,
		},
		{
			name:   "deterministic valid key vector",
			data:   []byte{0x9f, 0x86, 0xd0, 0x81, 0x88, 0x4c, 0x7d, 0x65, 0x9a, 0x2f, 0xea, 0xa0, 0xc5, 0x5a, 0xd0, 0x15, 0xa3, 0xbf, 0x4f, 0x1b, 0x2b, 0x0b, 0x82, 0x2c, 0xd1, 0x5d, 0x6c, 0x15, 0xb0, 0xf0, 0x0a, 0x08},
			result: true,
		},
	}

	v := NewBitRandomnessValidator(1e-6)

	for i, tt := range tests {
		e, ok := v.Validate(tt.data)
		if ok != tt.result {
			t.Fatalf("failed on %d (%s): expected: %t, got: %t (entropy: %f)", i, tt.name, tt.result, ok, e)
		}
	}
}

func TestBitRandomnessValidatorWithLowThresholdOnCSPRNG(t *testing.T) {
	t.Parallel()

	v := NewBitRandomnessValidator(1e-6)
	const iterations = 100

	for range iterations {
		r := random.NewRandom().GetBytes(32)
		e, ok := v.Validate(r)
		if !ok {
			t.Fatalf("validate failed (entropy %f): %x", e, r[:10])
		}
		// t.Logf("entropy=%f, bytes=%x...", e, r[:10])
	}
}

func TestBitRandomnessValidatorWithHighThresholdOnCSPRNG(t *testing.T) {
	t.Parallel()

	v := NewBitRandomnessValidator(0.01)
	const iterations = 100

	passed := 0
	for range iterations {
		r := random.NewRandom().GetBytes(32)
		e, ok := v.Validate(r)
		if ok {
			passed++
		}
		_ = e
		// t.Logf("entropy=%f, bytes=%x...", e, r[:10])
	}

	if passed < 90 {
		t.Fatalf("too many failures: passed %d/%d", passed, iterations)
	}
}
