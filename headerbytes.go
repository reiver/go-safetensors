package safetensors

import (
	"codeberg.org/reiver/go-erorr"
	"codeberg.org/reiver/go-field"
)

func headerBytes(raw []byte) ([]byte, error) {
	headerSize, err := headerLengthPrefix(raw)
	if nil != err {
		return nil, err
	}

	if len(raw) < lenHeaderLengthPrefix+headerSize {
		var err error = erorr.Errors{ErrHeaderLengthPrefixTooBig,ErrFileTooSmall}
		err = erorr.Wrap(err, "values of header length prefix exceeds file size",
			field.Int("file-size", len(raw)),
			field.Int("header-length-prefix-size", lenHeaderLengthPrefix),
			field.Int("header-size", headerSize),
		)
		return nil, err
	}

	return raw[lenHeaderLengthPrefix:lenHeaderLengthPrefix+headerSize], nil
}
