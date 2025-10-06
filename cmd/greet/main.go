package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	flag.CommandLine.SetOutput(os.Stdout)

	progName := filepath.Base(os.Args[0])
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "Usage: %s [flags] [name...]\n", progName)
		fmt.Fprintln(flag.CommandLine.Output(), "\nOutputs a friendly greeting. Provide a name to personalize the greeting.\n")
		fmt.Fprintln(flag.CommandLine.Output(), "  -shout")
		fmt.Fprintln(flag.CommandLine.Output(), "      print the greeting in uppercase\n")
	}

	shout := flag.Bool("shout", false, "print the greeting in uppercase")
	flag.Parse()

	target := "world"
	if flag.NArg() > 0 {
		target = strings.Join(flag.Args(), " ")
	}

	message := fmt.Sprintf("Hello, %s!", target)
	if *shout {
		message = strings.ToUpper(message)
	}

	fmt.Println(message)
}
