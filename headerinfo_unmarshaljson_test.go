package safetensors

import (
	"testing"

	"encoding/json"
	"reflect"

	"github.com/reiver/go-safetensors/dtype"
)

func TestHeaderInfo_UnmarshalJSON(t *testing.T) {
	tests := []struct{
		JSON     []byte
		Expected headerInfo
	}{
		{
			JSON: []byte(`{
				"format": "pt"
			}`),
			Expected: headerInfo{
				Format: "pt",
			},
		},
		{
			JSON: []byte(`{
				"dtype": "F32",
				"shape": [30522, 768],
				"data_offsets": [0, 93765632]
			}`),
			Expected: headerInfo{
				DType:       dtype.F32,
				Shape:       []uint{30522, 768},
				DataOffsets: [2]uint{0, 93765632},
			},
		},
		{
			JSON: []byte(`{
				"dtype": "F16",
				"shape": [768],
				"data_offsets": [93765632, 93767168]
			}`),
			Expected: headerInfo{
				DType:       dtype.F16,
				Shape:       []uint{768},
				DataOffsets: [2]uint{93765632, 93767168},
			},
		},
	}

	for testNumber, test := range tests {
		var actual headerInfo

		err := json.Unmarshal(test.JSON, &actual)
		if nil != err {
			t.Errorf("For test #%d, did not expect an error but actually got one.", testNumber)
			t.Logf("ERROR: %s", err)
			t.Logf("JSON:\n%s", test.JSON)
			continue
		}

		expected := test.Expected

		if !reflect.DeepEqual(expected, actual) {
			t.Errorf("For test #%d, the actual header-info is not what was expected..", testNumber)
			t.Logf("EXPECTED:\n%#v", expected)
			t.Logf("ACTUAL:\n%#v", actual)
			t.Logf("JSON:\n%s", test.JSON)
			continue
		}
	}
}
