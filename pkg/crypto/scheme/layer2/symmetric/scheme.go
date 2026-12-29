package symmetric

import (
	"bytes"
	"errors"
	"fmt"
	"math"

	"github.com/number571/go-peer/pkg/crypto/random"
	"github.com/number571/go-peer/pkg/crypto/scheme/layer2"
	"github.com/number571/go-peer/pkg/crypto/symmetric"
	"github.com/number571/go-peer/pkg/encoding"
)

const (
	// IV + LenData[Int32] + AuthTag
	// 16 + 4 + 16 = 36 additional bytes to origin message
	CMessageHeadSize = 0 +
		1*symmetric.CCipherIVSize +
		1*encoding.CSizeUint32 +
		1*symmetric.CCipherAuthTagSize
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
	if scheme.fPayloadLimit > math.MaxUint32 {
		return nil, errors.Join(ErrPayloadGTUint32Size, fmt.Errorf("payload limit = %d", scheme.fPayloadLimit)) //nolint:err113
	}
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
	cipher, ok := pKey.(symmetric.ICipher)
	if !ok {
		return nil, ErrInvalidKeyType
	}

	var (
		payloadLimit = p.fPayloadLimit
		resultSize   = uint64(len(pMsg))
	)

	if resultSize > payloadLimit {
		return nil, ErrLimitMessageSize
	}

	return p.encryptWithPadding(cipher, pMsg, payloadLimit-resultSize), nil
}

func (p *sScheme) DecryptMessage(pKeysContainer layer2.IKeysContainer, pMsg []byte) (layer2.IParticipantKey, []byte, error) {
	if uint64(len(pMsg)) != p.fMessageSize {
		return nil, nil, ErrInvalidMessageSize
	}

	ciphersList, ok := getCiphersList(pKeysContainer)
	if !ok {
		return nil, nil, ErrInvalidKeyType
	}

	for _, cipher := range ciphersList {
		decMsg := cipher.DecryptBytes(pMsg)
		if decMsg == nil || len(decMsg) < encoding.CSizeUint32 {
			continue
		}

		lenb := [encoding.CSizeUint32]byte{}
		copy(lenb[:], decMsg[:encoding.CSizeUint32])
		msg := decMsg[encoding.CSizeUint32:]

		msgSize := encoding.BytesToUint32(lenb)
		if msgSize > uint32(len(msg)) { // nolint: gosec
			// protocol violated: invalid struct -> return key
			return cipher, nil, ErrDecodeMessage
		}

		return cipher, msg[:msgSize], nil
	}

	return nil, nil, ErrDecryptMessage
}

func (p *sScheme) encryptWithPadding(
	pCipher symmetric.ICipher,
	pMsg []byte,
	pPaddSize uint64,
) []byte {
	var (
		rand = random.NewRandom()
		padd = rand.GetBytes(pPaddSize)
	)

	lenb := encoding.Uint32ToBytes(uint32(len(pMsg))) // nolint: gosec
	data := bytes.Join([][]byte{lenb[:], pMsg, padd}, []byte{})

	return pCipher.EncryptBytes(data)
}

func getCiphersList(pKeysContainer layer2.IKeysContainer) ([]symmetric.ICipher, bool) {
	listKeys := pKeysContainer.List()
	result := make([]symmetric.ICipher, 0, len(listKeys))

	for _, k := range listKeys {
		cipher, ok := k.(symmetric.ICipher)
		if !ok {
			return nil, false
		}
		result = append(result, cipher)
	}

	return result, true
}
