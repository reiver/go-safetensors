package dtype

import (
	"github.com/reiver/go-safetensors/internal/cpu"
	"github.com/reiver/go-safetensors/kind"
)

type DType string

func (receiver DType) BitSize() int {
	switch receiver {
	case F4:
		return 4
	case F6_E3M2:
		return 6
	case F6_E2M3:
		return 6
	case BOOL:
		return 8
	case U8:
		return 8
	case I8:
		return 8
	case F8_E5M2:
		return 8
	case F8_E4M3:
		return 8
	case F8_E8M0:
		return 8
	case F8_E4M3FNUZ:
		return 8
	case F8_E5M2FNUZ:
		return 8
	case I16:
		return 16
	case U16:
		return 16
	case I32:
		return 32
	case U32:
		return 32
	case I64:
		return 64
	case U64:
		return 64
	case F16:
		return 16
	case BF16:
		return 16
	case F32:
		return 32
	case F64:
		return 64
	case C64:
		return 64
	default:
		return -1
	}
}

func (receiver DType) Kind() kind.Kind {
	if !cpu.IsLittleEndian() {
		return kind.Unsupported
	}

	switch receiver {
	case C64:
		return kind.Complex64


	case F32:
		return kind.Float32
	case F64:
		return kind.Float64

	case I8:
		return kind.Int8
	case I16:
		return kind.Int16
	case I32:
		return kind.Int32
	case I64:
		return kind.Int64


	case U8:
		return kind.Uint8
	case U16:
		return kind.Uint16
	case U32:
		return kind.Uint32
	case U64:
		return kind.Uint64


	default:
		return kind.Unsupported
	}
}

func (receiver DType) String() string {
	return string(receiver)
}
