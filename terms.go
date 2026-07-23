package main

import (
	"strconv"
	"strings"
)

func abs[T ~int | ~int8 | ~int16 | ~int32 | ~int64](x T) T {
	if x < 0 {
		return -x
	}
	return x
}

func isNum(str string) bool {
	_, err := strconv.Atoi(str)

	return err == nil
}

func isStr(str string) bool {
	_, err := strconv.Atoi(str)

	return err != nil
}

func isLabel(line string) bool {
	return strings.Contains(line, ":")
}

func isImm08(str string) bool {
	val, err := strconv.ParseInt(str, 0, 32)
	if err != nil {
		return false
	}

	return val < 256
}

func isImm16(str string) bool {
	val, err := strconv.ParseInt(str, 0, 32)
	if err != nil {
		return false
	}

	return val > 255
}

func getImm08(str string) (int, error) {
	val, err := strconv.ParseInt(str, 0, 32)
	if err != nil {
		return 0, err
	}

	return int(val), nil
}

func getImm16(str string) (int, error) {
	return getImm08(str)
}
