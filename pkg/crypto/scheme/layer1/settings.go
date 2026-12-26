package layer1

import (
	"github.com/number571/go-peer/pkg/crypto/keybuilder"
	"github.com/number571/go-peer/pkg/crypto/symmetric"
)

var (
	_ IConstructSettings = &sConstructSettings{}
	_ ISettings          = &sSettings{}
)

type SConstructSettings sConstructSettings
type sConstructSettings struct {
	FSettings ISettings
	FParallel uint64
}

type SSettings sSettings
type sSettings struct {
	FWorkSizeBits uint64
	FNetworkKey   string

	fCipher   symmetric.ICipher
	fKeyProof []byte
}

func NewConstructSettings(pSett *SConstructSettings) IConstructSettings {
	return (&sConstructSettings{
		FSettings: pSett.FSettings,
		FParallel: pSett.FParallel,
	}).mustNotNull()
}

func NewSettings(pSett *SSettings) ISettings {
	return (&sSettings{
		FWorkSizeBits: pSett.FWorkSizeBits,
		FNetworkKey:   pSett.FNetworkKey,
	}).process()
}

func (p *sConstructSettings) mustNotNull() IConstructSettings {
	if p.FSettings == nil {
		panic(`p.FSettings == nil`)
	}
	return p
}

func (p *sConstructSettings) GetSettings() ISettings {
	return p.FSettings
}

func (p *sConstructSettings) GetParallel() uint64 {
	return p.FParallel
}

func (p *sSettings) process() ISettings {
	// the network_key must have good entropy
	keyBuilder := keybuilder.NewKeyBuilder().WithSalt([]byte(cStaticSalt))
	keys := keyBuilder.Build([]byte(p.FNetworkKey), symmetric.CCipherKeySize<<1)

	p.fCipher = symmetric.NewCipher(keys[:symmetric.CCipherKeySize])
	p.fKeyProof = keys[symmetric.CCipherKeySize:]
	return p
}

func (p *sSettings) GetWorkSizeBits() uint64 {
	return p.FWorkSizeBits
}

func (p *sSettings) GetNetworkKey() string {
	return p.FNetworkKey
}
