package main

import (
	"flag"
	"fmt"
	"os"
)

func usage() {
	_, _ = fmt.Fprintf(os.Stderr, "usage: %s [inputfile]\n", os.Args[0])
	flag.PrintDefaults()
	os.Exit(2)
}

func main() {
	var err error
	flag.Usage = usage
	doDecode := flag.Bool("d", false, "decode the target")

	flag.Parse()

	args := flag.Args()

	if len(args) < 1 {
		fmt.Println("Input file is missing!")
		os.Exit(1)
	}

	if *doDecode {

		decoder := NewDecoder(args[0])

		err := decoder.Decode()
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to decode: %v\n", err)
			return
		}
		return
	}

	encoder := NewEncoder(args[0])

	err = encoder.Encode()

	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to encode: %v\n", err)
	}

}
