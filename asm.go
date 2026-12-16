package main

import (
	"fmt"
	"strings"
)

type asmLine struct {
	line   int
	text   string
	fields []string
}

type asmType []asmLine

func (a *asmType) Dump() {
	for i := range *a {
		fmt.Printf("%04d %s\n", i, (*a)[i].text)
	}
}

func (a *asmType) Count() int {
	return len(*a)
}

func (a *asmType) Symbols() (symType, error) {
	sym := symType{}

	var ip uint16 = 0

	for i := range *a {
		line := &(*a)[i]

		if isLabel(line.text) {
			// label

			label := strings.TrimSuffix(line.text, ":")

			sym[label] = ip
		} else {
			// instruction fields

			line.fields = strings.FieldsFunc(line.text, func(r rune) bool {
				return r == ',' || r == ' '
			})

			// sanity check

			if !isInst(line.fields[0]) {
				return nil, fmt.Errorf("invalid instruction: %s", line.fields[0])
			}

			// get byte size

			bsz, err := getSize(line)
			if err != nil {
				return nil, err
			}

			// increment pointer

			ip += bsz
		}
	}

	return sym, nil
}

func (a *asmType) Assemble(sym symType) (binType, error) {
	bin := binType{}

	var ip uint16 = 0

	for i := range *a {
		line := &(*a)[i]

		if !isLabel(line.text) {
			// split instruction fields

			line.fields = strings.FieldsFunc(line.text, func(r rune) bool {
				return r == ',' || r == ' '
			})

			// get encoding

			bsz, enc, err := getBinary(line, sym)
			if err != nil {
				return binType{}, err
			}

			inst := binInst{ip: ip, bin: enc, asm: line.text}

			bin = append(bin, inst)

			// increment pointer

			ip += bsz
		}
	}

	return bin, nil
}
