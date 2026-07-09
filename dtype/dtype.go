package dtype

type DType string

func (receiver DType) String() string {
	return string(receiver)
}
