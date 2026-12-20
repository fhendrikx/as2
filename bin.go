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
		std bool
	}
	binType []binInst
)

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

		sym, err := sym.FindIP((*b)[i].ip, symLBL)
		if err == nil {
			fmt.Fprintf(file, "\n%s:\n", sym)
		}

		// binary

		if (*b)[i].std {
			// standard instruction

			fmt.Fprintf(file, "%04x: ", (*b)[i].ip)

			c := 0

			for _, v := range (*b)[i].bin {
				fmt.Fprintf(file, "%04x ", v)

				c += 5
			}

			// asm

			fmt.Fprintf(file, "%s%s\n", strings.Repeat(" ", (20-c)), (*b)[i].asm)
		} else {
			// something else

			fmt.Fprintf(file, "\n%s\n", (*b)[i].asm)
		}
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
