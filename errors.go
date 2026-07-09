package safetensors

import (
	"codeberg.org/reiver/go-erorr"
)

const (
	ErrFileTooSmall             = erorr.Error("safetensors: file too small")
	ErrHeaderLengthPrefixTooBig = erorr.Error("safetensors: header length prefix too big")
	ErrHeaderParsingError       = erorr.Error("safetensors: header parsing error")
	ErrReceiverNil              = erorr.Error("safetensors: receiver nil")
)
