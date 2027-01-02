package symmetric

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/subtle"

	"github.com/number571/go-peer/pkg/crypto/hashing"
	"github.com/number571/go-peer/pkg/crypto/keybuilder"
	"github.com/number571/go-peer/pkg/crypto/random"
	"github.com/number571/go-peer/pkg/encoding"
)

var (
	_ ICipher = &sAESCipher{}
)

const (
	CCipherBlockSize  = aes.BlockSize
	CCipherKeySize    = 32 // 256-bit
	CCipherSaltSize   = 16
	CCipherCTXTagSize = 32
	CCipherHeaderSize = CCipherSaltSize + CCipherCTXTagSize
)

var (
	gStaticIV = []byte("__ivcounter:gp__")
)

const (
	gStaticInitEncInfo = "__initenc:gp__"
	gStaticEncryptInfo = "__encrypt:gp__"
)

func init() {
	if len(gStaticIV) != CCipherBlockSize {
		panic("cipher: len(static_iv) != block_size")
	}
}

type sAESCipher struct {
	fKey    []byte
	fHasher hashing.IHasher
}

func NewCipher(pKey []byte) ICipher {
	keyCopy := bytes.Clone(pKey)
	return &sAESCipher{
		fKey:    keyCopy,
		fHasher: hashing.NewHMACHasher(keyCopy, []byte(gStaticInitEncInfo)),
	}
}

func (p *sAESCipher) EncryptBytes(pMsg []byte) []byte {
	salt := random.NewRandom().GetBytes(CCipherSaltSize)

	keyBuilder := keybuilder.NewKeyBuilder(keybuilder.HKDF).
		WithSalt(salt).
		WithInfo(gStaticEncryptInfo)

	keys := keyBuilder.Build(p.fKey, CCipherKeySize<<1)
	defer clear(keys)

	encKey := keys[:CCipherKeySize]
	macKey := keys[CCipherKeySize:]

	block, err := aes.NewCipher(encKey)
	if err != nil {
		return nil
	}

	ciphertext := make([]byte, len(pMsg))
	ctr := cipher.NewCTR(block, gStaticIV)
	ctr.XORKeyStream(ciphertext, pMsg)

	ctxTag := p.computeCTXTag(macKey, salt, ciphertext)

	res := make([]byte, 0, CCipherHeaderSize+len(ciphertext))
	res = append(res, salt...)
	res = append(res, ciphertext...)
	res = append(res, ctxTag...)
	return res
}

func (p *sAESCipher) DecryptBytes(pMsg []byte) []byte {
	msgLen := len(pMsg)
	if msgLen < CCipherHeaderSize {
		return nil
	}

	salt := pMsg[:CCipherSaltSize]
	ciphertext := pMsg[CCipherSaltSize : msgLen-CCipherCTXTagSize]
	ctxTag := pMsg[msgLen-CCipherCTXTagSize:]

	keyBuilder := keybuilder.NewKeyBuilder(keybuilder.HKDF).
		WithSalt(salt).
		WithInfo(gStaticEncryptInfo)

	keys := keyBuilder.Build(p.fKey, CCipherKeySize<<1)
	defer clear(keys)

	encKey := keys[:CCipherKeySize]
	macKey := keys[CCipherKeySize:]

	expectedCTXTag := p.computeCTXTag(macKey, salt, ciphertext)
	if subtle.ConstantTimeCompare(ctxTag, expectedCTXTag) != 1 {
		return nil
	}

	block, err := aes.NewCipher(encKey)
	if err != nil {
		return nil
	}

	plaintext := make([]byte, len(ciphertext))
	ctr := cipher.NewCTR(block, gStaticIV)
	ctr.XORKeyStream(plaintext, ciphertext)

	return plaintext
}

func (p *sAESCipher) computeCTXTag(macKey, salt, ciphertext []byte) []byte {
	toHash := make([]byte, 0, CCipherBlockSize+CCipherSaltSize+len(ciphertext))
	toHash = append(toHash, gStaticIV...)
	toHash = append(toHash, salt...)
	toHash = append(toHash, ciphertext...)
	defer clear(toHash)

	ctxTag := hashing.NewHMACHasher(macKey, toHash).ToBytes()
	return ctxTag[:CCipherCTXTagSize]
}

func (p *sAESCipher) ToBytes() []byte {
	return bytes.Clone(p.fKey)
}

func (p *sAESCipher) ToString() string {
	return encoding.HexEncode(p.fKey)
}

func (p *sAESCipher) GetHasher() hashing.IHasher {
	return p.fHasher
}
