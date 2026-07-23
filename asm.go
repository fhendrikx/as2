package main

import (
	"fmt"
	"strings"
)

type (
	asmType []string
)

func (a *asmType) Dump() {
	for i := range *a {
		fmt.Printf("%04d %s\n", i, (*a)[i])
	}
}

func (a *asmType) Count() int {
	return len(*a)
}

func (a *asmType) Symbols() (symType, error) {
	sym := symType{}

	ip := 0

	for _, asm := range *a {
		if isLabel(asm) {
			// label

			label := strings.TrimSuffix(asm, ":")

			sym[label] = ip
		} else {
			// instruction fields

			fields := strings.FieldsFunc(asm, func(r rune) bool {
				return r == ',' || r == ' '
			})

			// sanity check

			if !isInst(fields[0]) {
				return nil, fmt.Errorf("invalid instruction: %s\n", fields[0])
			}

			// get byte size

			bsz, err := getInstSize(fields)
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

	ip := 0

	for _, asm := range *a {
		if isLabel(asm) {
			// label

			// no-op
		} else {
			// instruction fields

			fields := strings.FieldsFunc(asm, func(r rune) bool {
				return r == ',' || r == ' '
			})

			// get encoding

			bsz, enc, err := getInstEncoding(fields, ip, sym)
			if err != nil {
				return binType{}, err
			}

			inst := binInst{ip: ip, bin: enc, asm: asm}

			bin = append(bin, inst)

			// increment pointer

			ip += bsz
		}
	}

	return bin, nil
}
