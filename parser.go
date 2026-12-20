package main

import (
	"errors"
	"fmt"
	"slices"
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

		if isReg(line.list[i]) {
			oper = append(oper, opREG)
		} else if isopRSP(line.list[i]) {
			oper = append(oper, opRSP)
		} else if isFlag(line.list[i]) {
			oper = append(oper, opFLG)
		} else if isImm(line.list[i]) {
			oper = append(oper, opIMM)
		} else if isDir(line.list[i]) {
			oper = append(oper, opDIR)
		} else if isInd(line.list[i]) {
			oper = append(oper, opIND)
		} else if isCond(line.list[i]) {
			// no-op
			// conditions are ignored when compiling operands
		} else if isLabel(line.list[i]) {
			oper = append(oper, opLBL)
		}
	}

	return oper, nil
}

func parseCond(line *asmLine) (uint16, error) {
	var cond uint16 = 0

	for i := range line.list {
		if isCond(line.list[i]) {
			flag, err := getCond(line.list[i])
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

	return instType{}, fmt.Errorf("unable to parse line: %s", line.text)
}
