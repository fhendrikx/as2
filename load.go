package main

import (
	"bufio"
	"io"
	"os"
	"strings"
)

func Load(name string) (asmType, error) {
	asm := asmType{}

	// open

	file, err := os.Open(name)
	if err != nil {
		return nil, err
	}

	read := bufio.NewReader(file)

	for {
		line, err := read.ReadString('\n')
		if err != nil {
			// EOF?

			if err == io.EOF {
				break
			}

			return nil, err
		}

		line = strings.TrimSpace(line)
		line = strings.ToLower(line)

		// ignore empty lines

		if len(line) > 0 {
			// ... or lines with comments

			if line[0] != '#' {
				asm = append(asm, line)
			}
		}
	}

	return asm, nil
}
