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
	symbols  bool
	listing  bool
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

	rootCmd.Flags().BoolVarP(&symbols, "symbols", "s", false, "Show symbols")
	rootCmd.Flags().BoolVarP(&listing, "listing", "l", false, "Generate listing")

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}

	// load file

	asm, err := Load(filename)
	if err != nil {
		fmt.Printf("error: unable to open file: %s\n", err)
		os.Exit(2)
	}

	basename := strings.TrimSuffix(filename, filepath.Ext(filename))

	// symbols

	sym, err := asm.Symbols()
	if err != nil {
		fmt.Printf("error: symbol table build failed: %s\n", err)
		os.Exit(3)
	}

	if symbols {
		sym.Dump()
	}

	// assemble

	bin, err := asm.Assemble(sym)
	if err != nil {
		fmt.Printf("error: assembly failed: %s\n", err)
		os.Exit(4)
	}

	// output - listing

	if listing {
		if err := bin.Listing(basename+".lst", sym); err != nil {
			fmt.Printf("error: unable to write listing: %s\n", err)
			os.Exit(5)
		}
	}

	// output - binary

	if err := bin.Save(basename + ".bin"); err != nil {
		fmt.Printf("error: unable to write binary: %s\n", err)
		os.Exit(6)
	}
}
