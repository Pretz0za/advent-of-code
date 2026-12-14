package parse

var (
	BufferSize       = 4096 // buffer for all ints + reader bytes
	StringBufferSize = 64   // string buffer for one int
)

type Reader interface {
	Read(b []byte) (n int, err error)
}
