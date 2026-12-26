package keybuilder

type IKeyBuilder interface {
	Build([]byte, uint64) []byte

	WithSalt([]byte) IKeyBuilder
	WithIters(uint64) IKeyBuilder
}
