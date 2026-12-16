package main

import (
	"errors"
	"fmt"
	"slices"
)

func parseCode(line *asmLine) ([]instType, error) {
	code, ok := instTab[line.fields[0]]

	if ok {
		return code, nil
	}

	return []instType{}, errors.New("unable to get instruction")
}

func parseOper(line *asmLine) ([]operType, error) {
	var oper []operType

	// check operands

	for i := range line.fields {

		// skip instruction
		if i == 0 {
			continue
		}

		if isReg(line.fields[i]) {
			oper = append(oper, REG)
		} else if isRSP(line.fields[i]) {
			oper = append(oper, RSP)
		} else if isFlag(line.fields[i]) {
			oper = append(oper, FLG)
		} else if isImm(line.fields[i]) {
			oper = append(oper, IMM)
		} else if isDir(line.fields[i]) {
			oper = append(oper, DIR)
		} else if isInd(line.fields[i]) {
			oper = append(oper, IND)
		} else if isCond(line.fields[i]) {
			// no-op
			// conditions are ignored when compiling operands
		} else if isLabel(line.fields[i]) {
			oper = append(oper, LBL)
		} else if isDest(line.fields[i]) {
			oper = append(oper, LBL)
		}
	}

	return oper, nil
}

func parseCond(line *asmLine) (uint16, error) {
	var cond uint16 = 0

	for i := range line.fields {
		if isCond(line.fields[i]) {
			flag, err := getCond(line.fields[i])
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
