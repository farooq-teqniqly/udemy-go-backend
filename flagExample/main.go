package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

const (
	success = iota
	fail
)
const (
	app     = "Flag Example"
	version = 1
)

const (
	fBanner     = "banner"
	fInputFile  = "input-file"
	fOutputFile = "output-file"
	fHelp       = "help"
)

var usages = map[string]string{
	fBanner:     "Show a user-specified banner message",
	fInputFile:  "Path to input file (required)",
	fOutputFile: "Path to output file (required)",
	fHelp:       "Show help",
}

func printError(msg string) {
	// Discarding the Fprintln results is safe here: if writing to stderr fails,
	// there is nowhere better to report it, and the non-zero exit status below
	// still tells the caller that the program failed.
	_, _ = fmt.Fprintln(os.Stderr, msg)
}

func main() {

	help := flag.Bool(fHelp, false, usages[fHelp])
	banner := flag.String(fBanner, "", usages[fBanner])
	inputFile := flag.String(fInputFile, "", usages[fInputFile])
	outputFile := flag.String(fOutputFile, "", usages[fOutputFile])

	flag.Parse()

	if *help {
		flag.PrintDefaults()
		os.Exit(success)
	}

	if strings.TrimSpace(*inputFile) == "" || strings.TrimSpace(*outputFile) == "" {
		printError("Error: Please provide input AND output files.")
		printError("Tip: Use --help for usage information.")
		os.Exit(fail)
	}

	if *banner != "" {
		fmt.Printf("Banner: %s\n", *banner)
	}

	fmt.Printf("Running %s version %d\n", app, version)
	fmt.Printf("Input file: %s\n", *inputFile)
	fmt.Printf("Output file: %s\n", *outputFile)

	os.Exit(success)
}
