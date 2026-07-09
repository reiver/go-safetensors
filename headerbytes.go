package safetensors

import (
	"codeberg.org/reiver/go-erorr"
	"codeberg.org/reiver/go-field"
)

func headerBytes(raw []byte) (bytes []byte, headerSize uint64, err error) {
	headerBytesSize, err := headerLengthPrefix(raw)
	if nil != err {
		return nil, 0, err
	}

	headerSize = lenHeaderLengthPrefix+headerBytesSize

	if uint64(len(raw)) < headerSize {
		var err error = erorr.Errors{ErrHeaderLengthPrefixTooBig,ErrFileTooSmall}
		err = erorr.Wrap(err, "values of header length prefix exceeds file size",
			field.Int("file-size", len(raw)),
			field.Uint64("header-length-prefix-size", lenHeaderLengthPrefix),
			field.Uint64("header-bytes-size", headerBytesSize),
		)
		return nil, 0, err
	}

	return raw[lenHeaderLengthPrefix:lenHeaderLengthPrefix+headerSize], headerSize, nil
}
