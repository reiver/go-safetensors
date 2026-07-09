package dtype

const (
	// boolean
	BOOL = DType("BOOL")

	// MXF4 <https://www.opencompute.org/documents/ocp-microscaling-formats-mx-v1-0-spec-final-pdf>
	F4 = DType("F4")

	// MXF6 <https://www.opencompute.org/documents/ocp-microscaling-formats-mx-v1-0-spec-final-pdf>
	F6_E2M3 = DType("F6_E2M3")

	// MXF6 <https://www.opencompute.org/documents/ocp-microscaling-formats-mx-v1-0-spec-final-pdf>
	F6_E3M2 = DType("F6_E3M2")

	// unsigned byte
	U8 = DType("U8")

	// signed byte
	I8 = DType("I8")

	// FP8 <https://arxiv.org/pdf/2209.05433.pdf>
	F8_E5M2 = DType("F8_E5M2")

	// FP8 <https://arxiv.org/pdf/2209.05433.pdf>
	F8_E4M3 = DType("F8_E4M3")

	// F8_E8M0 https://www.opencompute.org/documents/ocp-microscaling-formats-mx-v1-0-spec-final-pdf
	F8_E8M0 = DType("F8_E8M0")

	// FP8 E4M3 (FNUZ) <https://arxiv.org/pdf/2206.02915.pdf>
	F8_E4M3FNUZ = DType("F8_E4M3FNUZ")

	// FP8 E5M2 (FNUZ) <https://arxiv.org/pdf/2206.02915.pdf>
	F8_E5M2FNUZ = DType("F8_E5M2FNUZ")

	// signed integer (16-bit)
	I16 = DType("I16")

	// unsigned integer (16-bit)
	U16 = DType("U16")

	// half-precision floating point
	F16 = DType("F16")

	// brain floating point
	BF16 = DType("BF16")

	// signed integer (32-bit)
	I32 = DType("I32")

	// unsigned integer (32-bit)
	U32 = DType("U32")

	// floating point (32-bit)
	F32 = DType("F32")

	// complex (32-bit parts)
	C64 = DType("C64")

	// floating point (64-bit)
	F64 = DType("F64")

	// signed integer (64-bit)
	I64 = DType("I64")

	// unsigned integer (64-bit)
	U64 = DType("U64")
)
