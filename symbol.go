package main

import (
	"fmt"
	"slices"
)

type (
	symType map[string]int
)

func (s symType) Dump() {
	// extract keys

	keys := make([]string, 0, len(s))

	for k := range s {
		keys = append(keys, k)
	}

	slices.Sort(keys)

	// print map

	for _, key := range keys {
		fmt.Printf("%8s => %04x\n", key, s[key])
	}
}

func (s symType) Count() int {
	return len(s)
}

func (s symType) Find(symbol string) (int, error) {
	val, ok := s[symbol]

	if ok {
		return val, nil
	}

	return 0, fmt.Errorf("unable to find symbol=%s", symbol)
}
