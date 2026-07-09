package safetensors

import (
	"encoding/binary"

	"codeberg.org/reiver/go-erorr"
	"codeberg.org/reiver/go-field"
)

const lenHeaderLengthPrefix = 8

// The .safetensors header is what is classically called a (64-bit) P-String.
// I.e., it is a string that is prefixed with the length of the string (rather than, for example, ending in a "null" character that specifies that the string has ended).
//
// Thus the first 8 bytes of a .safetensors file is little-endian uint64.
// The value of this uint64 tells you how many bytes immediately after is is the rest of the header.
//
// Thus function (headerLengthPrefix) reads the first 8 bytes of the .safetensors file.
// Interprets it as a little-endian uint64.
// And returns it.
func headerLengthPrefix(raw []byte) (uint64, error) {
	if len(raw) < lenHeaderLengthPrefix {
		var err error = ErrFileTooSmall
		err = erorr.Wrap(err, "file smaller than header-length-prefix size",
			field.Int("file-size", len(raw)),
			field.Int("header-length-prefix-size", lenHeaderLengthPrefix),
		)
		return 0, err
	}

	return binary.LittleEndian.Uint64(raw[:lenHeaderLengthPrefix]), nil
}
