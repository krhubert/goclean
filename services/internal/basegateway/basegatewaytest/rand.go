package basegatewaytest

import (
	"io"
)

// RandStubReader is a stub implementation of the Rand interface
type RandStubReader struct {
	r io.Reader
}

// NewRandStubReader returns a RandStubReader that uses the provided io.Reader
func NewRandStubReader(r io.Reader) RandStubReader {
	return RandStubReader{r: r}
}

func (r RandStubReader) Read(b []byte) (n int, err error) {
	return r.r.Read(b)
}
