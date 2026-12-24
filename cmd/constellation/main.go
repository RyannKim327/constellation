package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/RyannKim327/constellation"
	"github.com/RyannKim327/constellation/dev"
)

var (
	showVersion bool
	command     string
)

func helpMessage() {
	out := flag.CommandLine.Output()
	fmt.Fprintf(out, "Usage of %s:\n\n", os.Args[0])
	fmt.Fprintln(out, "Commands:")
	fmt.Fprint(out, "  dev     start the hot-reload development server\n")
	fmt.Fprint(out, "  init    create a starter app (use --pwa for PWA assets)\n")
	fmt.Fprint(out, "  migrate create/update tables from model structs and .sql files\n\n")
	fmt.Fprintln(out, "Flags:")
	flag.PrintDefaults()
}

func parseFlag(args []string) {
	flag.Usage = helpMessage
	flag.BoolVar(&showVersion, "v", false, "show version")
	if err := flag.CommandLine.Parse(args); err != nil {
		log.Fatal(err)
	}
	command = flag.Arg(0)
}

func main() {
	parseFlag(os.Args[1:])

	if showVersion {
		fmt.Printf("constellation %s\n", constellation.Version)
		return
	}

	switch command {
	case "dev":
		dev.Run()
	case "init":
		if err := runInit(flag.Args()[1:]); err != nil {
			log.Fatal(err)
		}
	case "help", "":
		helpMessage()
	case "migrate":
		if err := runMigrate(flag.Args()[1:]); err != nil {
			log.Fatal(err)
		}
	default:
		log.Fatalf("unknown command: %s", command)
	}
}
