package main

import (
	"bufio"
	"fmt"
	"os"

	bs "github.com/dgryski/go-bitstream"
)

type Encoder struct {
	source string
	data   []byte
}

func NewEncoder(source string) *Encoder {
	return &Encoder{
		source: source,
	}
}

func (encoder *Encoder) Encode() error {

	data, err := encoder.readFile()

	if err != nil {
		return err
	}

	freqMap := makeFrequencyMap(data)

	root := NewFromFrequency(freqMap)

	table := NewTable()

	table.BuildTable(root)

	return encodeFile(encoder.source+".bin", data, root, table)
}

func (encoder *Encoder) readFile() ([]byte, error) {
	data, err := os.ReadFile(encoder.source)

	if err != nil {
		return nil, err
	}

	return data, nil
}

func makeFrequencyMap(data []byte) *FrequencyMap {
	freqMap := make(FrequencyMap)

	for i := range data {
		if _, ok := freqMap[data[i]]; !ok {
			freqMap[data[i]] = 1
		} else {
			freqMap[data[i]]++
		}
	}

	return &freqMap
}

func encodeFile(target string, data []byte, tree *HuffNode, table *HuffTable) error {
	var err error

	f, err := os.Create(target)

	defer f.Close()

	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "failed to create file: %s\n", target)
	}

	defer f.Close()

	of := bufio.NewWriter(f)
	buf := bufio.NewWriter(of)
	bw := bs.NewWriter(buf)

	// encode size
	dataLen := len(data)
	err = bw.WriteBits(uint64(uint32(dataLen)), 32)

	//encode tree
	err = tree.Encode(bw)
	if err != nil {
		return err
	}

	if err := bw.Flush(bs.Zero); err != nil {
		return err
	}
	if err := buf.Flush(); err != nil { // push bufio's buffer to the file
		return err
	}
	if err != nil {
		return err
	}

	for i := range data {

		code := table.Table[data[i]]

		for j := range code.Code {
			if code.Code[j] == '1' {
				err = bw.WriteBit(true)
			} else {
				err = bw.WriteBit(false)
			}

			if err != nil {
				_, _ = fmt.Fprintf(os.Stderr, "Failed to write to file\n")
				return err
			}
		}

	}
	fmt.Println()

	err = bw.Flush(bs.Zero)
	if err != nil {
		return err
	}

	err = of.Flush()
	if err != nil {
		return err
	}
	return nil
}
