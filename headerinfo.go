package safetensors

import (
	"github.com/reiver/go-safetensors/dtype"
)

// headerInfo represents a part of the .safetensors file format header.
// An example .safetensors file format header looks like this:
//
//	{
//		"__metadata__": {
//			"format": "pt"
//		},
//		"embeddings.weight": {
//			"dtype": "F32",
//			"shape": [30522, 768],
//			"data_offsets": [0, 93765632]
//		},
//		"layer1.bias": {
//			"dtype": "F16",
//			"shape": [768],
//			"data_offsets": [93765632, 93767168]
//		}
//	}
//
// It is JSON.
// (Although usually not with the spacing to make it "pretty" like this.)
//
// It is a JSON object with a bunch of keys.
//
// The "__metadata__" key is a special one.
//
// The values of all except for one key ("__metadata__") has the same shape, with the fields: "dtype", "shape", "data_offsets".
//
// The value of the special "__metadata__" just has one field: "format".
//
// headerInfo is meant to accommodate both shapes.
// If it is for "__metadata__" then only the "format" / `Format` field is valid.
// If it is for any other, then the "format" / `Format` field is not valid, but the rest are valid.
type headerInfo struct {
	DType       dtype.DType `json:"dtype"`
	Format      string      `json:"format"`
	Shape       []uint      `json:"shape"`
	DataOffsets [2]uint     `json:"data_offsets"`
}
