package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	archive, dest, quiet := "", ".", false
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "--dir", "-dir":
			i++
			if i >= len(args) {
				return usage()
			}
			dest = args[i]
		case "--quiet", "-quiet":
			quiet = true
		case "--help", "-h":
			return usage()
		default:
			if strings.HasPrefix(arg, "-") {
				return usage()
			}
			if archive != "" {
				return usage()
			}
			archive = arg
		}
	}
	if archive == "" {
		return usage()
	}
	files, err := Extract(archive, dest)
	if err != nil {
		fmt.Fprintf(os.Stderr, "safeextract: %v\n", err)
		return 1
	}
	if !quiet {
		for _, name := range files {
			fmt.Println(name)
		}
	}
	return 0
}

func usage() int {
	fmt.Fprintln(os.Stderr, "usage: safeextract bundle.tar --dir out/ [--quiet]")
	return 2
}
