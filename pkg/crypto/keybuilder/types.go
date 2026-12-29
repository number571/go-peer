package keybuilder

import "hash"

type IKeyBuilder interface {
	Build([]byte, uint64) []byte

	WithInfo(string) IKeyBuilder
	WithSalt([]byte) IKeyBuilder
	WithIters(uint64) IKeyBuilder
}

type IKDF func(h func() hash.Hash, secret []byte, salt []byte, info string, iters, keyLength int) []byte
