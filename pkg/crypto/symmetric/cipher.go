package symmetric

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/subtle"
	"encoding/binary"
	"sync/atomic"
	"time"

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

const (
	gStaticInitCipherInfo = "__init_cipher:gp__"
	gStaticHashCipherInfo = "__hash_cipher:gp__"
	gStaticEncryptInfo    = "__encrypt:gp__"
	gStaticSIVTagInfo     = "__siv_tag:gp__"
	gStaticSaltHedgeInfo  = "__salt_hedge:gp__"
)

type sAESCipher struct {
	fMasterKey []byte
	fMainKey   []byte
	fSaltKey   []byte
	fHasher    hashing.IHasher
	counter    atomic.Uint64
}

func NewCipher(pKey []byte) ICipher {
	masterKey := bytes.Clone(pKey)

	keys := keybuilder.NewKeyBuilder(keybuilder.HKDF).
		WithInfo(gStaticInitCipherInfo).
		Build(masterKey, 3*CCipherKeySize)

	return &sAESCipher{
		fMasterKey: masterKey,
		fMainKey:   keys[:CCipherKeySize],
		fSaltKey:   keys[CCipherKeySize : CCipherKeySize<<1],
		fHasher:    hashing.NewHMACHasher(keys[CCipherKeySize<<1:], []byte(gStaticHashCipherInfo)),
	}
}

func (p *sAESCipher) EncryptBytes(pMsg []byte) []byte {
	salt := p.computeHedgedSalt(pMsg)

	keyBuilder := keybuilder.NewKeyBuilder(keybuilder.HKDF).
		WithSalt(salt).
		WithInfo(gStaticEncryptInfo)

	keys := keyBuilder.Build(p.fMainKey, CCipherKeySize<<1)
	defer clear(keys)

	encKey := keys[:CCipherKeySize]
	macKey := keys[CCipherKeySize:]

	sivTag := p.computeSIVTag(macKey, salt, pMsg)
	block, err := aes.NewCipher(encKey)
	if err != nil {
		return nil
	}

	ciphertext := make([]byte, len(pMsg))
	ctr := cipher.NewCTR(block, sivTag[:CCipherBlockSize])
	ctr.XORKeyStream(ciphertext, pMsg)

	res := make([]byte, 0, CCipherHeaderSize+len(ciphertext))
	res = append(res, salt...)
	res = append(res, ciphertext...)
	res = append(res, sivTag...)
	return res
}

func (p *sAESCipher) DecryptBytes(pMsg []byte) []byte {
	msgLen := len(pMsg)
	if msgLen < CCipherHeaderSize {
		return nil
	}

	salt := pMsg[:CCipherSaltSize]
	ciphertext := pMsg[CCipherSaltSize : msgLen-CCipherCTXTagSize]
	sivTag := pMsg[msgLen-CCipherCTXTagSize:]

	keyBuilder := keybuilder.NewKeyBuilder(keybuilder.HKDF).
		WithSalt(salt).
		WithInfo(gStaticEncryptInfo)

	keys := keyBuilder.Build(p.fMainKey, CCipherKeySize<<1)
	defer clear(keys)

	encKey := keys[:CCipherKeySize]
	macKey := keys[CCipherKeySize:]

	block, err := aes.NewCipher(encKey)
	if err != nil {
		return nil
	}

	plaintext := make([]byte, len(ciphertext))
	ctr := cipher.NewCTR(block, sivTag[:CCipherBlockSize])
	ctr.XORKeyStream(plaintext, ciphertext)

	expectedSIVTag := p.computeSIVTag(macKey, salt, plaintext)
	if subtle.ConstantTimeCompare(sivTag, expectedSIVTag) != 1 {
		clear(plaintext)
		return nil
	}

	return plaintext
}

func (p *sAESCipher) computeHedgedSalt(pMsg []byte) []byte {
	randBytes := random.NewRandom().GetBytes(CCipherSaltSize)

	cnt := p.counter.Add(1)
	var cntBuf [8]byte
	binary.BigEndian.PutUint64(cntBuf[:], cnt)

	var timeBuf [8]byte
	binary.BigEndian.PutUint64(timeBuf[:], uint64(time.Now().UnixNano())) //nolint:gosec

	toHash := make([]byte, 0, len(gStaticSaltHedgeInfo)+len(randBytes)+len(cntBuf)+len(timeBuf)+len(pMsg))
	toHash = append(toHash, []byte(gStaticSaltHedgeInfo)...)
	toHash = append(toHash, randBytes...)
	toHash = append(toHash, cntBuf[:]...)
	toHash = append(toHash, timeBuf[:]...)
	toHash = append(toHash, pMsg...)
	defer clear(toHash)

	salt := hashing.NewHMACHasher(p.fSaltKey, toHash).ToBytes()
	return salt[:CCipherSaltSize]
}

func (p *sAESCipher) computeSIVTag(macKey, salt, plaintext []byte) []byte {
	toHash := make([]byte, 0, len(gStaticSIVTagInfo)+CCipherSaltSize+len(plaintext))
	toHash = append(toHash, gStaticSIVTagInfo...)
	toHash = append(toHash, salt...)
	toHash = append(toHash, plaintext...)
	defer clear(toHash)

	sivTag := hashing.NewHMACHasher(macKey, toHash).ToBytes()
	return sivTag[:CCipherCTXTagSize]
}

func (p *sAESCipher) ToBytes() []byte {
	return bytes.Clone(p.fMasterKey)
}

func (p *sAESCipher) ToString() string {
	return encoding.HexEncode(p.fMasterKey)
}

func (p *sAESCipher) GetHasher() hashing.IHasher {
	return p.fHasher
}
