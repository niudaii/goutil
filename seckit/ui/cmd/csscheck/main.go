package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/niudaii/goutil/seckit/ui/csscheck"
)

func main() {
	root := flag.String("root", "", "SecOps workspace containing all ten sites and goutil (required)")
	flag.Parse()
	if *root == "" || flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	results, err := csscheck.CheckSuite(*root)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	total := 0
	for _, result := range results {
		fmt.Printf("%s: %d source files, %d violations\n", result.Site, result.Files, len(result.Violations))
		for _, violation := range result.Violations {
			fmt.Println(violation)
		}
		total += len(result.Violations)
	}
	if total > 0 {
		os.Exit(1)
	}
}
