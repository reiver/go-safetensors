package safetensors

// File represents a .safetensors file.
//
// See also:
//
//	• [Parse]
type File struct {
	header map[string]headerInfo
	data   []byte
}

// Close closes a [File].
//
// Close makes [File] fit the [io.Closer] interface.
func (receiver *File) Close() error {
	if nil == receiver {
		return nil
	}

	receiver.header = nil
	receiver.data   = nil

	return nil
}

// Parse sets the value of [File] based on raw bytes.
func Parse(file *File, raw []byte) error {
	if nil == file {
		return ErrFileNil
	}
	if len(raw) <= 0 {
		return ErrBytesNil
	}

	headerMap, bytes, err := split(raw)
	if nil != err {
		return err
	}

	file.header = headerMap
	file.data   = bytes

	return nil
}
