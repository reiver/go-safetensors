package safetensors

import (
	"codeberg.org/reiver/go-erorr"
)

const (
	ErrBytesNil                 = erorr.Error("safetensors: nil bytes")
	ErrFileNil                  = erorr.Error("safetensors: nil file")
	ErrFileTooSmall             = erorr.Error("safetensors: file too small")
	ErrHeaderLengthPrefixTooBig = erorr.Error("safetensors: header length prefix too big")
	ErrHeaderParsingError       = erorr.Error("safetensors: header parsing error")
	ErrReceiverNil              = erorr.Error("safetensors: receiver nil")
)

const (
	errOsFileNil = erorr.Error("safetensors: nil *os.File")
)
