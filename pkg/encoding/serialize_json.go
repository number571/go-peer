package encoding

import (
	"bytes"
	"encoding/json"
	"errors"
)

func SerializeJSON(pData interface{}) ([]byte, error) {
	var buf bytes.Buffer

	// `encoding/json` package implicitly replaces characters:
	// '&', '<', '>' to unicode runes '\u0026', '\u003c', '\u003e'
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)

	if err := enc.Encode(pData); err != nil {
		return nil, err
	}

	return bytes.TrimSpace(buf.Bytes()), nil
}

func DeserializeJSON(pData []byte, pRes interface{}) error {
	if err := json.Unmarshal(pData, pRes); err != nil {
		return errors.Join(ErrDeserialize, err)
	}
	return nil
}
