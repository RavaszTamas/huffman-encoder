package main

import (
	"bufio"
	"bytes"
	"os"

	bs "github.com/dgryski/go-bitstream"
)

type Decoder struct {
	source string
}

func NewDecoder(target string) *Decoder {
	return &Decoder{
		source: target,
	}
}

func (decoder *Decoder) Decode() error {
	data, err := os.ReadFile(decoder.source)
	r := bytes.NewReader(data)
	br := bs.NewReader(bufio.NewReader(r))

	if err != nil {
		return err
	}

	size, err := readSize(br)

	if err != nil {
		return err
	}

	tree, err := decodeTree(br)

	if err != nil {
		return err
	}

	buff := make([]byte, size)

	for i := range buff {

		char, err := tree.FindNextToken(br)

		if err != nil {
			return err
		}

		buff[i] = char
	}

	cwd, err := os.Getwd()

	if err != nil {
		return err
	}

	err = os.WriteFile(cwd+"/"+decoder.source+".decoded", buff, 0644)

	if err != nil {
		return err
	}

	return nil

}

func decodeTree(br *bs.BitReader) (*HuffNode, error) {
	bit, err := br.ReadBit()
	if err != nil {
		return nil, err
	}
	if bit == true {
		char, err := br.ReadByte()
		if err != nil {
			return nil, err
		}
		return NewLeaf(char, 0), nil
	}

	l, err := decodeTree(br)
	if err != nil {
		return nil, err
	}
	r, err := decodeTree(br)
	if err != nil {
		return nil, err
	}

	return NewInternal(0, l, r), nil

}

func readSize(br *bs.BitReader) (int32, error) {
	res, err := br.ReadBits(32)
	if err != nil {
		return 0, err
	}

	return int32(uint32(res)), err

}
