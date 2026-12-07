package encoding

import (
	"errors"

	yaml "gopkg.in/yaml.v2"
)

func SerializeYAML(pData interface{}) ([]byte, error) {
	res, err := yaml.Marshal(pData)
	return res, err
}

func DeserializeYAML(pData []byte, pRes interface{}) error {
	if err := yaml.Unmarshal(pData, pRes); err != nil {
		return errors.Join(ErrDeserialize, err)
	}
	return nil
}
