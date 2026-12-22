package main

import (
	"fmt"
	"os"
	"slices"
)

type symCat uint16

const (
	symLBL symCat = iota
	symDEF
)

type symItem struct {
	ip  uint16
	cat symCat
}

type symType map[string]symItem

func (s symType) Add(name string, ip uint16, cat symCat) error {
	if _, exists := s[name]; exists {
		return fmt.Errorf("duplicate symbol: %s", name)
	}
	s[name] = symItem{ip: ip, cat: cat}
	return nil
}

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
		fmt.Fprintf(file, "%16s: %04x ", key, s[key].ip)

		switch s[key].cat {
		case symLBL:
			fmt.Fprintf(file, "[label]\n")

		case symDEF:
			fmt.Fprintf(file, "[define]\n")
		}
	}

	if err := file.Close(); err != nil {
		return err
	}

	return nil
}

func (s symType) Count() int {
	return len(s)
}

func (s symType) FindSymbol(symbol string) (uint16, error) {
	val, ok := s[symbol]

	if ok {
		return val.ip, nil
	}

	return 0, fmt.Errorf("unable to find symbol: %s", symbol)
}

func (s symType) FindIP(ip uint16, cat symCat) (string, error) {
	for name, item := range s {
		if item.ip == ip && item.cat == cat {
			return name, nil
		}
	}
	return "", fmt.Errorf("unable to find symbol")
}
