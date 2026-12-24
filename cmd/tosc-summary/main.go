package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/sasha-ilatovskii/tpaac"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	flags := flag.NewFlagSet("tosc-summary", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	maxNodes := flags.Int("max-nodes", 200, "maximum number of nodes to print in the compact tree")
	if err := flags.Parse(args); err != nil {
		return 1
	}
	if flags.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: tosc-summary [--max-nodes N] <touchosc.xml|project.tosc>")
		return 1
	}

	file, err := os.Open(flags.Arg(0))
	if err != nil {
		fmt.Fprintf(os.Stderr, "tosc-summary: %s\n", err)
		return 1
	}
	defer file.Close()

	summary, err := tpaac.SummarizeTouchOSCXML(file, tpaac.SummaryOptions{MaxNodes: *maxNodes})
	if err != nil {
		fmt.Fprintf(os.Stderr, "tosc-summary: %s\n", err)
		return 1
	}
	fmt.Print(summary)
	return 0
}
