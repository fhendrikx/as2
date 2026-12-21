package main

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
)

func isIns(str string) bool {
	// valid instructions are in the instTab
	_, ok := instTab[str]

	return ok
}

func isReg(str string) bool {
	// format: %rx
	if str[0] != '%' {
		return false
	}

	// valid registers are in the regsTab
	_, ok := regsTab[str]

	return ok
}

func getReg(str string) (uint16, error) {
	reg, ok := regsTab[str]

	if ok {
		return reg, nil
	}

	return 0, errors.New("unrecognised register")
}

func isRSP(str string) bool {
	// format: %sp
	return str == "%sp"
}

func isFlag(str string) bool {
	// format: &flag
	if str[0] != '&' {
		return false
	}

	_, ok := flagTab[str]

	return ok
}

func getFlag(str string) (uint16, error) {
	reg, ok := flagTab[str]

	if ok {
		return reg, nil
	}

	return 0, errors.New("unrecognised flag")
}

func isImm(str string) bool {
	// format: $0 or $0x0000
	match, _ := regexp.MatchString("^\\$(0x[0-9a-f]+|[0-9]+)$", str)

	return match
}

func getImm(str string) (uint16, error) {
	str = strings.TrimPrefix(str, "$")
	num, err := strconv.ParseInt(str, 0, 32)
	if err != nil {
		return 0, err
	}

	return uint16(num), nil
}

func isDir(str string) bool {
	// format: (0) or (0x0000) or (label)
	match, _ := regexp.MatchString("^\\((0x[0-9a-f]+|[0-9]+|[0-9a-z_]+)\\)$", str)

	return match
}

func getDir(str string, sym symType) (uint16, error) {
	// format: (0) or (0x0000)

	match, _ := regexp.MatchString("^\\((0x[0-9a-f]+|[0-9]+)\\)$", str)

	if match {
		num, err := strconv.ParseInt(strings.Trim(str, "()"), 0, 32)
		if err != nil {
			return 0, err
		}

		return uint16(num), nil
	}

	// format: (label)

	adr, err := sym.FindSymbol(strings.Trim(str, "()"))
	if err != nil {
		return 0, err
	}

	return adr, nil
}

func isInd(str string) bool {
	// format: (%rx) or (%rx + 0x0000)
	match, _ := regexp.MatchString("^\\(\\%r[0-3]+|\\%r[0-3]+\\s+\\+\\s+0x[0-9a-f]+\\)$", str)

	return match
}

func getInd(str string) (uint16, uint16, error) {
	reg, off, ext := strings.Cut(strings.Trim(str, "()"), "+")

	// format: (%rx)
	val, err := getReg(strings.TrimSpace(reg))
	if err != nil {
		return 0, 0, err
	}

	if !ext {
		return val, 0, nil
	}

	// fomrat: (%rx + offset)
	num, err := strconv.ParseInt(strings.TrimSpace(off), 0, 32)
	if err != nil {
		return 0, 0, err
	}

	return val, uint16(num), nil
}

func isLabel(str string) bool {
	// format: a-z0-9_
	match, _ := regexp.MatchString("^[a-z0-9_]+$", str)

	return match
}

func isCond(str string) bool {
	// format: |cond or |!cond
	if str[0] != '|' {
		return false
	}

	_, ok := condTab[str]

	return ok
}

func getCond(str string) (uint16, error) {
	reg, ok := condTab[str]

	if ok {
		return reg, nil
	}

	return 0, errors.New("unrecognised condition")
}
