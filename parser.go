package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

func parseCode(line *asmLine) ([]instType, error) {
	code, ok := instTab[line.list[0]]

	if ok {
		return code, nil
	}

	return []instType{}, errors.New("unable to get instruction")
}

func parseOper(line *asmLine) ([]operType, error) {
	var oper []operType

	// check operands

	for i := range line.list {

		// skip instruction
		if i == 0 {
			continue
		}

		str := strings.TrimSpace(line.list[i])

		switch {
		case isFLG(str):
			// flag: &flag
			oper = append(oper, opFLG)

		case isREG(str):
			// register: %rx
			oper = append(oper, opREG)

		case isRSP(str):
			// register: %sp
			oper = append(oper, opRSP)

		case isIMM(str):
			// immediate: $256, $0x100
			oper = append(oper, opIMM)

		case strings.HasPrefix(str, "(") && strings.HasSuffix(str, ")"):
			// direct and indirect addressing

			inner := strings.TrimSpace(str[1 : len(str)-1])
			switch {
			case isDIR(inner):
				// direct: 256, 0x100
				oper = append(oper, opDIR)

			case isLBL(inner):
				// direct: label
				oper = append(oper, opDIR)

			case strings.Contains(inner, "+"):
				// indirect + offset: %rx + 256
				reg, off, ok := strings.Cut(inner, "+")

				if ok && isREG(strings.TrimSpace(reg)) && isOFF(strings.TrimSpace(off)) {
					oper = append(oper, opIND)
					oper = append(oper, opOFF)
				}

			case isREG(inner):
				// indirect: %rx
				oper = append(oper, opIND)

			}

		case isCND(str):
			// cond: |cond
			// no-op during assembly

		case isLBL(str):
			// label: label
			oper = append(oper, opLBL)

		default:
			return oper, fmt.Errorf("unrecognised operand: %s", str)
		}
	}

	return oper, nil
}

func parseCond(line *asmLine) (uint16, error) {
	var cond uint16 = 0

	for i := range line.list {
		if isCND(line.list[i]) {
			flag, err := getCND(line.list[i])
			if err != nil {
				return 0, err
			}

			cond |= flag
		}
	}

	return cond, nil
}

func parseInst(line *asmLine) (instType, error) {
	// parse code

	code, err := parseCode(line)
	if err != nil {
		return instType{}, err
	}

	// parse operands

	oper, err := parseOper(line)
	if err != nil {
		return instType{}, err
	}

	// match instructions and operands

	for i := range len(code) {
		// did we find an operands match?

		if slices.Equal(code[i].ops, oper) {
			return code[i], nil
		}
	}

	return instType{}, getError("unable to parse line", line)
}
