package main

import (
	"bufio"
	"io"
	"os"
	"strings"
)

func Load(name string) (asmType, error) {
	asm := asmType{}

	// open file

	file, err := os.Open(name)
	if err != nil {
		return nil, err
	}

	read := bufio.NewReader(file)
	cntr := 1

	for {
		line, err := read.ReadString('\n')
		if err != nil {
			// EOF?

			if err == io.EOF {
				break
			}

			return nil, err
		}

		// trim line and lower case

		line, _, _ = strings.Cut(line, "#")
		line = strings.TrimSpace(line)
		line = strings.ToLower(line)

		// list of fields

		list := strings.FieldsFunc(line, func(r rune) bool {
			return r == ',' || r == ' '
		})

		// ignore empty lines

		if len(line) > 0 {
			asm = append(asm, asmLine{
				line: cntr,
				text: line,
				list: list,
			})
		}

		cntr++
	}

	return asm, nil
}
