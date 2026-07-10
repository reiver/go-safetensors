package cpu

import (
	gocpu "golang.org/x/sys/cpu"
)

// IsLittleEndian returns whethr the CPU is little-endian or not.
//
// Its implementation assumes that big-endian and little-endian are the only 2 options.
func IsLittleEndian() bool {
	return !gocpu.IsBigEndian
}
