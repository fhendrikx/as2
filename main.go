package main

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

	rootCmd.Flags().BoolVarP(&symFlag, "symFlag", "s", false, "Show symbols")
	rootCmd.Flags().BoolVarP(&lstFlag, "lstFlag", "l", false, "Generate listing")

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}

	// load file

	asm, err := Load(filename)
	if err != nil {
		fmt.Printf("error: %s\n", err)
		os.Exit(2)
	}

	basename := strings.TrimSuffix(filename, filepath.Ext(filename))
	asmCount = asm.Count()

	// symFlag

	sym, err := asm.Symbols()
	if err != nil {
		fmt.Printf("error: %s\n", err)
		os.Exit(3)
	}

	symCount = sym.Count()

	if symFlag {
		sym.Dump()
	}

	// assemble

	bin, err := asm.Assemble(sym)
	if err != nil {
		fmt.Printf("error: %s\n", err)
		os.Exit(4)
	}

	// output - lstFlag

	if lstFlag {
		if err := bin.Listing(basename+".lst", sym); err != nil {
			fmt.Printf("error: %s\n", err)
			os.Exit(5)
		}
	}

	// output - binary

	if err := bin.Save(basename + ".bin"); err != nil {
		fmt.Printf("error: %s\n", err)
		os.Exit(6)
	}

	binCount = bin.Count()

	fmt.Printf("%06d instructions\n", asmCount)
	fmt.Printf("%06d symbols\n", symCount)
	fmt.Printf("%06d bytes\n", binCount)
}
