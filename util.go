package main

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
)

func isInst(str string) bool {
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
	return str == "%sp"
}

func isFlag(str string) bool {
	// format: &fl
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
	// format: $0x0000 | 0000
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
	// format: (0x0000) | (0000)
	match, _ := regexp.MatchString("^\\((0x[0-9a-f]+|[0-9]+)\\)$", str)

	return match
}

func getDir(str string) (uint16, error) {
	num, err := strconv.ParseInt(strings.Trim(str, "()"), 0, 32)
	if err != nil {
		return 0, err
	}

	return uint16(num), nil
}

func isInd(str string) bool {
	// format: (%rx)
	match, _ := regexp.MatchString("^\\(\\%r[0-3]+\\)$", str)

	return match
}

func getInd(str string) (uint16, error) {
	reg := strings.Trim(str, "()")
	return getReg(reg)
}

func isLabel(str string) bool {
	// format: label:
	return strings.Contains(str, ":")
}

func isDest(str string) bool {
	match, _ := regexp.MatchString("^[a-z0-9]+$", str)

	return match
}

func isCond(str string) bool {
	// format: |cd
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
