package main

import (
	"io"
	"os"
	"strings"
)

type rot13Reader struct {
	r io.Reader
}

func isAbcChar(c byte) bool {
	if c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' {
		return true
	}

	return false
}

func calcRot13(c byte) byte {
	beginSym := byte('a')
	endSym := byte('z')

	if c >= 'A' && c <= 'Z' {
		beginSym = 'A'
		endSym = 'Z'
	}

	rot13B := c + 13
	remainder := rot13B % endSym

	if remainder != rot13B {
		rot13B = remainder + beginSym
	}

	return rot13B
}

func (r13 rot13Reader) Read(p []byte) (int, error) {
	b := make([]byte, 1)

	_, err := r13.r.Read(b)

	if isAbcChar(b[0]) {
		p[0] = calcRot13(b[0])
	} else {
		p[0] = b[0]
	}

	if err != nil {
		return 0, err
	}

	return len(p), nil
}

func main() {
	s := strings.NewReader("Lbh penpxrq gur pbqr!")
	r := rot13Reader{s}
	io.Copy(os.Stdout, &r)
}
