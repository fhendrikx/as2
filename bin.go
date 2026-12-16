package main

import (
	"encoding/binary"
	"fmt"
	"os"
	"strings"
)

type (
	binInst struct {
		ip  uint16
		bin []uint16
		asm string
	}
	binType []binInst
)

func (b *binType) Dump() {
	for i := range *b {
		fmt.Printf("%04x - ", (*b)[i].ip)

		for _, v := range (*b)[i].bin {
			fmt.Printf("%04x ", v)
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
				fmt.Fprintf(file, "\n%s:\n", k)
			}
		}

		// address

		fmt.Fprintf(file, "%04x - ", (*b)[i].ip)

		// binary

		c := 0

		for _, v := range (*b)[i].bin {
			fmt.Fprintf(file, "%04x ", v)

			c += 5
		}

		// asm

		fmt.Fprintf(file, "%s%s\n", strings.Repeat(" ", (15-c)), (*b)[i].asm)
	}

	file.Close()

	return nil
}

func (b *binType) Save(name string, bigFlag bool) error {
	// endianess

	var endian binary.ByteOrder = binary.LittleEndian

	if bigFlag {
		endian = binary.BigEndian
	}

	// create

	file, err := os.Create(name)
	if err != nil {
		return err
	}

	// binary (byte by byte)

	for i := range *b {
		for _, v := range (*b)[i].bin {
			if err = binary.Write(file, endian, uint16(v)); err != nil {
				return err
			}
		}
	}

	file.Close()

	return nil
}
