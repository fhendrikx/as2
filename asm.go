package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type asmLine struct {
	line int      // line count
	text string   // line text
	list []string // list of line fields
}

type asmType []asmLine

func align(ip, align uint16) uint16 {
	if align == 0 {
		return ip
	}
	return (align - (ip % align)) % align
}

func (a *asmType) Count() int {
	return len(*a)
}

func (a *asmType) Symbols() (symType, error) {
	sym := symType{}

	var ip uint16 = 0

	// find all potential symbols in the code

	for i := range *a {
		line := &(*a)[i]

		if strings.Contains(line.text, ":") {
			// label

			label := strings.TrimSpace(strings.TrimSuffix(line.text, ":"))

			if err := sym.Add(label, ip, symLBL); err != nil {
				return nil, err
			}
		} else if strings.Contains(line.text, ".align") {
			// align

			val := strings.TrimSpace(strings.TrimPrefix(line.text, ".align"))
			num, err := strconv.ParseUint(val, 0, 16)
			if err != nil {
				return nil, err
			}

			// increment pointer

			ip += align(ip, uint16(num))

		} else if strings.Contains(line.text, ".dw") {
			// define

			label := strings.TrimSpace(strings.TrimPrefix(line.text, ".dw"))

			if err := sym.Add(label, ip, symDEF); err != nil {
				return nil, err
			}

			// increment pointer

			ip += 1

		} else if strings.Contains(line.text, ".fill") {
			// fill

			lst := strings.Fields(strings.TrimSpace(strings.TrimPrefix(line.text, ".fill")))
			if len(lst) != 2 {
				return nil, fmt.Errorf(".fill expects 2 arguments")
			}

			num, err := strconv.ParseUint(lst[0], 0, 16)
			if err != nil {
				return nil, err
			}

			// increment pointer

			ip += uint16(num)

		} else {
			// sanity check

			if !isIns(line.list[0]) {
				return nil, fmt.Errorf("invalid instruction: %s", line.list[0])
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

		if strings.Contains(line.text, ":") {
			// no-op
		} else if strings.Contains(line.text, ".align") {
			// align

			val := strings.TrimSpace(strings.TrimPrefix(line.text, ".align"))
			num, err := strconv.ParseUint(val, 0, 16)
			if err != nil {
				return nil, err
			}

			alg := align(ip, uint16(num))
			pad := make([]uint16, alg)

			ins := binInst{ip: ip, bin: pad, asm: line.text, std: false}
			bin = append(bin, ins)

			// increment pointer

			ip += alg

		} else if strings.Contains(line.text, ".dw") {
			// define word

			pad := make([]uint16, 1)

			ins := binInst{ip: ip, bin: pad, asm: line.text, std: true}
			bin = append(bin, ins)

			// increment pointer

			ip += 1

		} else if strings.Contains(line.text, ".fill") {
			// fill

			lst := strings.Fields(strings.TrimSpace(strings.TrimPrefix(line.text, ".fill")))
			if len(lst) != 2 {
				return nil, fmt.Errorf(".fill expects 2 arguments")
			}

			num, err := strconv.ParseUint(lst[0], 0, 16)
			if err != nil {
				return nil, err
			}

			val, err := strconv.ParseUint(lst[1], 0, 16)
			if err != nil {
				return nil, err
			}

			pad := slices.Repeat([]uint16{uint16(val)}, int(uint16(num)))

			ins := binInst{ip: ip, bin: pad, asm: line.text, std: false}
			bin = append(bin, ins)

			// increment pointer

			ip += uint16(num)

		} else {
			// get encoding

			bsz, enc, err := getBinary(line, sym)
			if err != nil {
				return binType{}, err
			}

			ins := binInst{ip: ip, bin: enc, asm: line.text, std: true}
			bin = append(bin, ins)

			// increment pointer

			ip += bsz
		}
	}

	return bin, nil
}
