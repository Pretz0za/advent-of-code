package parse

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
)

type state struct {
	currToken bytes.Buffer
	currArray []int
}

func ParseIntsString(str string) []int {
	return ParseIntsReader(strings.NewReader(str))
}

func ParseIntsFile(filepath string) []int {
	file, err := os.Open(filepath)
	if err != nil {
		panic("cannot open file")
	}

	return ParseIntsReader(file)
}

func ParseIntsReader(reader Reader) []int {
	s := state{}
	s.currToken.Grow(StringBufferSize)
	buffer := make([]byte, BufferSize)
	s.currArray = make([]int, 0, BufferSize)
	count := 0

	for {
		n, err := reader.Read(buffer)
		if count != 0 {
			s.currArray = slices.Grow(s.currArray, BufferSize)
		}
		println(fmt.Sprintf("reading again, err: %d, n: %s", n, err))
		if err == io.EOF {
			println(fmt.Sprintf("returning, count: %d, len: %d", count, len(s.currArray)))
			return s.currArray
		}
		for i := range n {
			b := buffer[i]
			if b < 0x30 || b > 0x39 { // not a digit
				str := s.currToken.String()
				num, err := strconv.Atoi(str)
				if err != nil {
					panic(fmt.Sprintf("non-number found, atoi() failed. str: %s, len: %d, currByte: %x", str, len(str), b))
				}
				s.currArray = append(s.currArray, num)
				s.currToken.Reset()
				count += 1
			} else {
				s.currToken.WriteByte(b)
			}
		}
	}
}
