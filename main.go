package main

import (
	"flag"
	"fmt"
	sortpkg "github.com/biryanim/wb_tech_sort_util/pkg/sort"
	"io"
	"log"
	"os"
	"sort"
)

func main() {
	var opts sortpkg.Options
	flag.IntVar(&opts.Column, "k", 1, "sort via a key; KEYDEF gives location and type")
	flag.BoolVar(&opts.NumericSort, "n", false, "compare according to string numerical value")
	flag.BoolVar(&opts.Reverse, "r", false, "reverse the result of comparisons")
	flag.BoolVar(&opts.Unique, "u", false, "output only unique lines")
	flag.BoolVar(&opts.MonthSort, "M", false, "compare (unknown) < 'JAN' < ... < 'DEC'")
	flag.BoolVar(&opts.IgnoreLeadingBlanks, "b", false, "ignore leading blanks")
	flag.BoolVar(&opts.CheckSorted, "c", false, "check for sorted input; do not sort")
	flag.BoolVar(&opts.HumanNumericSort, "h", false, "compare human readable numbers (e.g., 2K 1G)")
	flag.Parse()

	var reader io.Reader

	if flag.NArg() == 0 {
		reader = os.Stdin
	} else {
		filename := flag.Arg(0)
		file, err := os.Open(filename)
		if err != nil {
			log.Fatalf("failed to open %s: %v", filename, err)
		}
		defer file.Close()
		reader = file
	}

	lines, err := sortpkg.ReadLines(reader)
	if err != nil {
		log.Fatalf("failed to read input: %v", err)
	}

	if opts.CheckSorted {
		if sortpkg.CheckSorted(lines, opts) {
			fmt.Fprintln(os.Stderr, "input is sorted")
		} else {
			fmt.Fprintln(os.Stderr, "input is unsorted")
			os.Exit(1)
		}
		return
	}

	sortable := sortpkg.Sorter{
		Lines:   lines,
		Options: opts,
	}
	sort.Sort(&sortable)

	if opts.Unique {
		lines = sortpkg.RemoveDuplicates(sortable.Lines)
	} else {
		lines = sortable.Lines
	}

	for _, line := range lines {
		fmt.Println(line)
	}
}
