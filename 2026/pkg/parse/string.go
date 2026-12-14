package parse

import (
	"io"
	"os"
	"strings"
)

func ParseStringFile(filepath string) string {
	file, err := os.Open(filepath)
	if err != nil {
		panic("cannot open file")
	}

	return ParseStringReader(file)
}

func ParseStringReader(reader Reader) string {
	buffer := make([]byte, BufferSize)
	sb := strings.Builder{}

	for {
		n, err := reader.Read(buffer)
		sb.Grow(BufferSize)

		sb.Write(buffer[:n])
		if err == io.EOF {
			return sb.String()
		}
	}
}
