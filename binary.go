package main

import (
	"encoding/binary"
	"fmt"
	"os"
	"strings"
)

type (
	binInst struct {
		ip  int
		bin []int
		asm string
	}
	binType []binInst
)

func (b *binType) Dump() {
	for i := range *b {
		fmt.Printf("%04x - ", (*b)[i].ip)

		for _, v := range (*b)[i].bin {
			fmt.Printf("%02x", v)
		}

		fmt.Printf("\n")
	}
}

func (b *binType) Count() int {
	d := 0

	for i := range *b {
		d += len((*b)[i].bin)
	}

	return d
}

func (b *binType) Listing(name string, sym symType) error {
	// create

	file, err := os.Create(name)
	if err != nil {
		return err
	}

	for i := range *b {
		// label?

		for k, v := range sym {
			if v == (*b)[i].ip {
				fmt.Fprintf(file, "\n[%s]\n", k)
			}
		}

		// address

		fmt.Fprintf(file, "%04x - ", (*b)[i].ip)

		// binary

		c := 0

		for _, v := range (*b)[i].bin {
			fmt.Fprintf(file, "%02x", v)

			c++
		}

		// asm

		fmt.Fprintf(file, "%s%s\n", strings.Repeat("  ", (8-c)), (*b)[i].asm)
	}

	file.Close()

	return nil
}

func (b *binType) Save(name string) error {
	// create

	file, err := os.Create(name)
	if err != nil {
		return err
	}

	// binary (byte by byte)

	for i := range *b {
		for _, v := range (*b)[i].bin {
			err = binary.Write(file, binary.LittleEndian, byte(v))
		}
	}

	file.Close()

	return nil
}
