package safetensors

import (
	"encoding/binary"
)

func headerLengthPrefix(raw []byte) (int, error) {
	const numBytes = 8

	if len(raw) < numBytes {
		return 0, ErrFileTooSmall
	}

	return int(binary.LittleEndian.Uint64(raw[:numBytes])), nil
}
