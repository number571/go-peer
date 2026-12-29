package keybuilder

import (
	"crypto/sha512"
)

var (
	_ IKeyBuilder = &sKeyBuilder{}
)

type sKeyBuilder struct {
	fKDF   IKDF
	fIters uint64
	fSalt  []byte
	fInfo  string
}

func NewKeyBuilder(pKDFfunc IKDF) IKeyBuilder {
	return &sKeyBuilder{
		fKDF: pKDFfunc,
	}
}

func (p *sKeyBuilder) WithIters(pIters uint64) IKeyBuilder {
	p.fIters = pIters
	return p
}

func (p *sKeyBuilder) WithInfo(pInfo string) IKeyBuilder {
	p.fInfo = pInfo
	return p
}

func (p *sKeyBuilder) WithSalt(pSalt []byte) IKeyBuilder {
	p.fSalt = pSalt
	return p
}

func (p *sKeyBuilder) Build(gSecret []byte, pKeyLen uint64) []byte {
	return p.fKDF(
		sha512.New,
		gSecret,
		p.fSalt,
		p.fInfo,
		int(p.fIters), //nolint:gosec
		int(pKeyLen),  //nolint:gosec
	)
}
