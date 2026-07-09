package safetensors

import (
	"encoding/binary"

	"codeberg.org/reiver/go-erorr"
	"codeberg.org/reiver/go-field"
)

const lenHeaderLengthPrefix = 8

func headerLengthPrefix(raw []byte) (int, error) {
	if len(raw) < lenHeaderLengthPrefix {
		var err error = ErrFileTooSmall
		err = erorr.Wrap(err, "file smaller than header-length-prefix size",
			field.Int("file-size", len(raw)),
			field.Int("header-length-prefix-size", lenHeaderLengthPrefix),
		)
		return 0, err
	}

	return int(binary.LittleEndian.Uint64(raw[:lenHeaderLengthPrefix])), nil
}
