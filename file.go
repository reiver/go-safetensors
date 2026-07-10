package safetensors

import (
	"os"

	"golang.org/x/sys/unix"

	"github.com/reiver/go-safetensors/kind"
)

// File represents a .safetensors file.
//
// See also:
//
//	• [Parse]
type File struct {
	header  map[string]headerInfo
	tensors []byte

	osfile   *os.File
	raw      []byte
	doMunmap bool
}

// Open opens a .safetensors file.
//
// Behind the scenes it uses mmap to do all this in a performant way.
func Open(file *File, filename string) error {
	if nil == file {
		return ErrFileNil
	}

	{
		osfile, err := os.Open(filename)
		if nil != err {
			return err
		}
		if nil == osfile {
			return errOsFileNil
		}

		file.osfile = osfile
	}

	fileinfo, err := file.osfile.Stat()
	if nil != err {
		return err
	}

	size := fileinfo.Size()
	if size <= 0 {
		return ErrFileTooSmall
	}

	{
		raw, err := unix.Mmap(int(file.osfile.Fd()), 0, int(size), unix.PROT_READ, unix.MAP_SHARED)
		if nil != err {
			return err
		}

		file.raw = raw
		file.doMunmap = true
	}

	err = Parse(file, file.raw)
	if nil != err {
		return err
	}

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

	headerMap, tensors, err := split(raw)
	if nil != err {
		return err
	}

	file.header  = headerMap
	file.tensors = tensors

	return nil
}

// Close closes a [File].
//
// Close makes [File] fit the [io.Closer] interface.
func (receiver *File) Close() error {
	if nil == receiver {
		return nil
	}

	if nil != receiver.osfile {
		defer receiver.osfile.Close()
	}
	if nil != receiver.raw && receiver.doMunmap {
		defer receiver.munmap()
	}

	receiver.header  = nil
	receiver.tensors = nil
	receiver.osfile  = nil

	return nil
}

func (receiver *File) munmap() error {
	if nil == receiver {
		return nil
	}
	if nil == receiver.raw {
		return nil
	}
	if !receiver.doMunmap {
		return nil
	}

	err := unix.Munmap(receiver.raw)
	if nil != err {
		return err
	}

	receiver.raw = nil

	return nil
}

// TensorElementType returns the element type, as a [kind.Kind], of the tensor with the provided name.
//
// Example usage:
//
//	k := file.TensorElementType("embeddings.LayerNorm.weight")
func (receiver *File) TensorElementType(name string) (kind.Kind, bool) {
	if nil == receiver {
		return kind.Unsupported, false
	}
	if len(receiver.header) <= 0 {
		return kind.Unsupported, false
	}

	info, found := receiver.header[name]
	if !found {
		return kind.Unsupported, false
	}

	k := info.DType.Kind()
	if kind.Unsupported == k {
		return kind.Unsupported, false
	}

	return k, true
}
