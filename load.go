package main

import (
	"bufio"
	"io"
	"os"
	"strings"
)

func Split(line string) []string {
	depth := 0
	return strings.FieldsFunc(line, func(r rune) bool {
		switch r {
		case '(':
			depth++
			return false
		case ')':
			if depth > 0 {
				depth--
			}
			return false
		}
		// we split the line but ignore stuff in parenthesis
		return depth == 0 && (r == ',' || r == ' ')
	})
}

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

		list := Split(line)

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
