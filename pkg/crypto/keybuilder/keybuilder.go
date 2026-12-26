package keybuilder

import (
	"crypto/hkdf"
	"crypto/sha512"
	"fmt"
)

var (
	_ IKeyBuilder = &sKeyBuilder{}
)

type sKeyBuilder struct {
	fIters uint64
	fSalt  []byte
}

func NewKeyBuilder() IKeyBuilder {
	return &sKeyBuilder{}
}

func (p *sKeyBuilder) WithIters(pIters uint64) IKeyBuilder {
	p.fIters = pIters
	return p
}

func (p *sKeyBuilder) WithSalt(pSalt []byte) IKeyBuilder {
	p.fSalt = pSalt
	return p
}

func (p *sKeyBuilder) Build(gSecret []byte, pKeyLen uint64) []byte {
	result, err := hkdf.Key(
		sha512.New,
		gSecret,
		p.fSalt,
		"",
		int(pKeyLen), //nolint:gosec
	)
	if err != nil {
		// if keyLength > 255 * size_in_bytes(sha512)
		// if GODEBUG=fips140=only & len(gPassword) < 14 byte
		panic(fmt.Sprintf("hkdf.build error: %s", err.Error())) //nolint:perfsprint
	}
	return result
}
