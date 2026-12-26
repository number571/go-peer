package layer1

var (
	_ IConstructSettings = &sConstructSettings{}
	_ ISettings          = &sSettings{}
)

type SConstructSettings sConstructSettings
type sConstructSettings struct {
	ISettings
	FParallel uint64
}

type SSettings sSettings
type sSettings struct {
	FWorkSizeBits uint64
	FNetworkKey   string
}

func NewConstructSettings(pSett *SConstructSettings) IConstructSettings {
	return (&sConstructSettings{
		ISettings: pSett.ISettings,
		FParallel: pSett.FParallel,
	}).mustNotNull()
}

func NewSettings(pSett *SSettings) ISettings {
	return &sSettings{
		FWorkSizeBits: pSett.FWorkSizeBits,
		FNetworkKey:   pSett.FNetworkKey,
	}
}

func (p *sConstructSettings) mustNotNull() IConstructSettings {
	if p.ISettings == nil {
		panic(`p.ISettings == nil`)
	}
	return p
}

func (p *sConstructSettings) GetParallel() uint64 {
	return p.FParallel
}

func (p *sSettings) GetWorkSizeBits() uint64 {
	return p.FWorkSizeBits
}

func (p *sSettings) GetNetworkKey() string {
	return p.FNetworkKey
}
