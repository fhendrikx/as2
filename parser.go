package main

import (
	"errors"
	"fmt"
	"slices"
)

func parseCode(fields []string) ([]instType, error) {
	code, ok := instTypeTab[fields[0]]

	if ok {
		fmt.Printf("%s\n", fields[0])

		return code, nil
	}

	return []instType{}, errors.New("unable to get instruction")
}

func parseOperands(fields []string) ([]operType, error) {
	var oper []operType

	if len(fields) > 1 {
		var op1 operType

		if isReg(fields[1]) {
			// register

			op1 = Reg
		} else if isImm08(fields[1]) {
			// 08bit imm

			op1 = Imm08
		} else if isImm16(fields[1]) {
			// 16bit imm

			op1 = Imm16
		} else {
			// label

			op1 = Label
		}

		oper = append(oper, op1)

		if len(fields) > 2 {
			var op2 operType

			if isReg(fields[2]) {
				// register

				op2 = Reg
			} else if isImm08(fields[2]) {
				// 08bit imm

				op2 = Imm08
			} else if isImm16(fields[2]) {
				// 16bit imm

				op2 = Imm16
			} else {
				// label

				op2 = Label
			}

			oper = append(oper, op2)
		}

		return oper, nil
	}

	return []operType{}, nil
}

func parseFields(fields []string) (instType, error) {
	// parse code

	code, err := parseCode(fields)
	if err != nil {
		return instType{}, err
	}

	fmt.Printf("FOUND %+v\n", code)

	// parse operands

	oper, err := parseOperands(fields)
	if err != nil {
		return instType{}, err
	}

	fmt.Printf("OPER %+v\n", oper)

	// match operands (looking at the code list)

	for i := range len(code) {
		fmt.Printf("CMP %+v\n", code[i].ops)
		fmt.Printf("=== %+v\n", oper)

		// did we find an operands match?

		if slices.Equal(code[i].ops, oper) {
			return code[i], nil
		}
	}

	return instType{}, errors.New("unable to parse instruction fields")
}
