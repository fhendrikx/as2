package main

import (
	"errors"
)

var regsTab = map[string]int{
	"%ax": 0,
	"%bx": 1,
	"%cx": 2,
	"%dx": 3,
}

func isReg(str string) bool {
	if str[0] != '%' {
		return false
	}

	_, ok := regsTab[str]

	return ok
}

func getReg(str string) (int, error) {
	reg, ok := regsTab[str]

	if ok {
		return reg, nil
	}

	return 0, errors.New("unable to get register")
}
