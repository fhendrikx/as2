package main

/**********************************************************************
 * AS2 Assembler
 *
 * Ferry Hendrikx, 2026
 **********************************************************************/

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

var (
	filename string
	asmCount int
	symCount int
	symFlag  bool
	lstFlag  bool
	bigFlag  bool
	binCount int
)

func main() {
	// command line parsing

	rootCmd := &cobra.Command{
		Use:   "as2 <file> [flags]",
		Short: "as2 assembler",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			filename = args[0]
		},
	}

	rootCmd.Flags().BoolVarP(&bigFlag, "big", "b", false, "Generate BigEndian Code")
	rootCmd.Flags().BoolVarP(&lstFlag, "lst", "l", false, "Save Listing Data")
	rootCmd.Flags().BoolVarP(&symFlag, "sym", "s", false, "Save Symbol Data")

	if err := rootCmd.Execute(); err != nil {
		os.Exit(0x01)
	}

	// load file

	asm, err := Load(filename)
	if err != nil {
		fmt.Printf("error: %s\n", err)
		os.Exit(0x02)
	}

	asmCount = asm.Count()
	basename := strings.TrimSuffix(filename, filepath.Ext(filename))

	// output - sym

	sym, err := asm.Symbols()
	if err != nil {
		fmt.Printf("error: %s\n", err)
		os.Exit(0x03)
	}

	symCount = sym.Count()

	if symFlag {
		if err := sym.Listing(basename + ".sym"); err != nil {
			fmt.Printf("error: %s\n", err)
			os.Exit(0x04)
		}
	}

	// assemble

	bin, err := asm.Assemble(sym)
	if err != nil {
		fmt.Printf("error: %s\n", err)
		os.Exit(0x08)
	}

	// output - lst

	if lstFlag {
		if err := bin.Listing(basename+".lst", sym); err != nil {
			fmt.Printf("error: %s\n", err)
			os.Exit(0x0E)
		}
	}

	// output - binary

	if err := bin.Save(basename+".bin", bigFlag); err != nil {
		fmt.Printf("error: %s\n", err)
		os.Exit(0x0F)
	}

	binCount = bin.Count()

	fmt.Printf("%05d instructions\n", asmCount)
	fmt.Printf("%05d symbols\n", symCount)
	fmt.Printf("%05d words\n", binCount)
}
