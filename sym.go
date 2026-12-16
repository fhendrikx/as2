package main

import (
	"fmt"
	"os"
	"slices"
)

type (
	symType map[string]uint16
)

func (s symType) Listing(name string) error {
	// create

	file, err := os.Create(name)
	if err != nil {
		return err
	}

	// extract keys

	keys := make([]string, 0, len(s))

	for k := range s {
		keys = append(keys, k)
	}

	slices.Sort(keys)

	// print map

	for _, key := range keys {
		fmt.Fprintf(file, "%16s: %04x\n", key, s[key])
	}

	file.Close()

	return nil
}

func (s symType) Count() int {
	return len(s)
}

func (s symType) Find(symbol string) (uint16, error) {
	val, ok := s[symbol]

	if ok {
		return val, nil
	}

	return 0, fmt.Errorf("unable to find symbol: %s", symbol)
}
