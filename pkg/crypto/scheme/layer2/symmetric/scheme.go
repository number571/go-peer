package symmetric

import (
	"bytes"
	"errors"
	"fmt"

	"github.com/number571/go-peer/pkg/crypto/keybuilder"
	"github.com/number571/go-peer/pkg/crypto/random"
	"github.com/number571/go-peer/pkg/crypto/scheme/layer2"
	"github.com/number571/go-peer/pkg/crypto/symmetric"
	"github.com/number571/go-peer/pkg/encoding"
)

const (
	cStaticSalt = "__layer2:symmetric__"
)

const (
	cSaltSize = 12 // salt for key generation
)

const (
	// Salt + IV(Nonce + Salt) + AuthTag + LenData[Int32]
	// 12 + 16 + 16 + 4 = 48 additional bytes to origin message
	CMessageHeadSize = 0 +
		1*cSaltSize +
		1*symmetric.CCipherIVSize +
		1*symmetric.CCipherBlockSize +
		1*encoding.CSizeUint32
)

func init() {
	scheme, err := NewScheme(128)
	if err != nil {
		panic(err)
	}
	if (scheme.GetMessageSize() - scheme.GetPayloadLimit()) != CMessageHeadSize {
		panic("incorrect calculated head size of message")
	}
}

var (
	_ layer2.IScheme = &sScheme{}
)

type sScheme struct {
	fMessageSize  uint64
	fPayloadLimit uint64
}

func NewScheme(pMessageSize uint64) (layer2.IScheme, error) {
	scheme := &sScheme{
		fMessageSize: pMessageSize,
	}

	encKey := make([]byte, symmetric.CCipherKeySize)
	cipher := symmetric.NewCipher(encKey)
	encMsg := scheme.encryptWithPadding(cipher, []byte{}, 0)

	structSize := uint64(len(encMsg))
	if structSize >= pMessageSize {
		return nil, errors.Join(ErrStructGTEMessageSize, fmt.Errorf("struct size = %d", structSize)) //nolint:err113
	}

	scheme.fPayloadLimit = pMessageSize - structSize
	return scheme, nil
}

func (p *sScheme) GetRandomKey() layer2.IParticipantKey {
	return symmetric.NewCipher(random.NewRandom().GetBytes(symmetric.CCipherKeySize))
}

func (p *sScheme) GetMessageSize() uint64 {
	return p.fMessageSize
}

func (p *sScheme) GetPayloadLimit() uint64 {
	return p.fPayloadLimit
}

func (p *sScheme) EncryptMessage(pKey layer2.IParticipantKey, pMsg []byte) ([]byte, error) {
	if _, ok := pKey.(symmetric.ICipher); !ok {
		return nil, ErrInvalidKeyType
	}

	var (
		payloadLimit = p.fPayloadLimit
		resultSize   = uint64(len(pMsg))
	)

	if resultSize > payloadLimit {
		return nil, ErrLimitMessageSize
	}

	return p.encryptWithPadding(pKey, pMsg, payloadLimit-resultSize), nil
}

func (p *sScheme) DecryptMessage(pKeysContainer layer2.IKeysContainer, pMsg []byte) (layer2.IParticipantKey, []byte, error) {
	if uint64(len(pMsg)) != p.fMessageSize {
		return nil, nil, ErrInvalidMessageSize
	}

	listKeys := pKeysContainer.List()
	salt := pMsg[:cSaltSize]

	var (
		decrypted bool
		resKey    layer2.IParticipantKey
		resMsg    []byte
	)

	for _, k := range listKeys {
		keyBuilderSalt := bytes.Join([][]byte{[]byte(cStaticSalt), salt}, []byte{})
		keyBuilder := keybuilder.NewKeyBuilder(keybuilder.HKDF).WithSalt(keyBuilderSalt)

		encKey := keyBuilder.Build(k.ToBytes(), symmetric.CCipherKeySize)
		decMsg := symmetric.NewCipher(encKey).DecryptBytes(pMsg[cSaltSize:])
		if decMsg == nil {
			continue
		}

		lenb := [encoding.CSizeUint32]byte{}
		copy(lenb[:], decMsg[:encoding.CSizeUint32])
		msg := decMsg[encoding.CSizeUint32:]

		msgSize := encoding.BytesToUint32(lenb)
		if msgSize > uint32(len(msg)) { // nolint: gosec
			return nil, nil, ErrDecodeMessage
		}

		decrypted = true
		resKey = k
		resMsg = msg[:msgSize]
	}

	if decrypted {
		return resKey, resMsg, nil
	}
	return nil, nil, ErrDecryptMessage
}

func (p *sScheme) encryptWithPadding(
	pKey layer2.IParticipantKey,
	pMsg []byte,
	pPaddSize uint64,
) []byte {
	var (
		rand = random.NewRandom()
		salt = rand.GetBytes(cSaltSize)
		padd = rand.GetBytes(pPaddSize)
	)

	lenb := encoding.Uint32ToBytes(uint32(len(pMsg))) // nolint: gosec
	data := bytes.Join([][]byte{lenb[:], pMsg, padd}, []byte{})

	keyBuilderSalt := bytes.Join([][]byte{[]byte(cStaticSalt), salt}, []byte{})
	keyBuilder := keybuilder.NewKeyBuilder(keybuilder.HKDF).WithSalt(keyBuilderSalt)

	encKey := keyBuilder.Build(pKey.ToBytes(), symmetric.CCipherKeySize)
	return bytes.Join([][]byte{
		salt,
		symmetric.NewCipher(encKey).EncryptBytes(data),
	}, []byte{})
}
