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

func isREG(str string) bool {
	// valid registers are in the regsTab
	_, ok := regsTab[str]

	return ok
}

func isRSP(str string) bool {
	// format: %sp
	return str == "%sp"
}

func isFLG(str string) bool {
	// valid flags are in the flagTab
	_, ok := flagTab[str]

	return ok
}

func isIMM(str string) bool {
	// format: $0 or $0x0000
	match, _ := regexp.MatchString("^\\$(0x[0-9a-f]+|[0-9]+)$", str)

	return match
}

func isDIR(str string) bool {
	_, err := strconv.ParseUint(strings.TrimSpace(str), 0, 16)
	return err == nil
}

func isOFF(str string) bool {
	_, err := strconv.ParseUint(strings.TrimSpace(str), 0, 16)
	return err == nil
}

func isCND(str string) bool {
	// valid conditions are in the condTab
	_, ok := condTab[str]

	return ok
}

func isLBL(str string) bool {
	// format: a-z0-9_
	match, _ := regexp.MatchString("^[a-z0-9_]+$", str)

	return match
}

func getREG(str string) (uint16, error) {
	reg, ok := regsTab[str]

	if ok {
		return reg, nil
	}

	return 0, errors.New("unrecognised register")
}

func getFLG(str string) (uint16, error) {
	reg, ok := flagTab[str]

	if ok {
		return reg, nil
	}

	return 0, errors.New("unrecognised flag")
}

func getIMM(str string, sym symType) (uint16, error) {
	// format: $100 or $0x100
	if isIMM(str) {
		str = strings.TrimPrefix(str, "$")
		num, err := strconv.ParseInt(str, 0, 32)
		if err != nil {
			return 0, err
		}

		return uint16(num), nil
	}

	// format: label
	adr, err := sym.FindSymbol(str)
	if err != nil {
		return 0, err
	}

	return adr, nil
}

func getDIR(str string, sym symType) (uint16, error) {
	// format: (256) or (0x100)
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

func getIND(str string) (uint16, uint16, error) {
	reg, off, ext := strings.Cut(strings.Trim(str, "()"), "+")

	// format: (%rx)
	val, err := getREG(strings.TrimSpace(reg))
	if err != nil {
		return 0, 0, err
	}

	if !ext {
		return val, 0, nil
	}

	// format: (%rx + offset)
	num, err := strconv.ParseInt(strings.TrimSpace(off), 0, 32)
	if err != nil {
		return 0, 0, err
	}

	return val, uint16(num), nil
}

func getCND(str string) (uint16, error) {
	reg, ok := condTab[str]

	if ok {
		return reg, nil
	}

	return 0, errors.New("unrecognised condition")
}
