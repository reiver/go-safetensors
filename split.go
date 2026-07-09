package safetensors

import (
	"encoding/json"

	"codeberg.org/reiver/go-erorr"
)

func split(raw []byte) (header map[string]headerInfo, rawTensors []byte, err error) {
	var headerMap map[string]headerInfo
	var headerSize uint64
	{
		var headerbytes []byte
		var err error
		headerbytes, headerSize, err = headerBytes(raw)
		if nil != err {
			return nil, nil, err
		}

		err = json.Unmarshal(headerbytes, &headerMap)
		if nil != err {
			var err error = erorr.Errors{ErrHeaderParsingError,err}
			err = erorr.Wrap(err, "failed to parse header as JSON")
			return nil, nil, err
		}
	}

	bytes := raw[headerSize:]

	return headerMap, bytes, nil
}
