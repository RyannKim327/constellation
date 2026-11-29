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
	fmt.Fprint(out, "  dev   start the hot-reload development server\n\n")
	fmt.Fprintln(out, "Flags:")
	flag.PrintDefaults()
}

func init() {
	parseFlag(os.Args[1:])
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
	if showVersion {
		fmt.Printf("constellation %s\n", constellation.Version)
		return
	}

	switch command {
	case "dev":
		dev.Run()
	case "help", "":
		helpMessage()
	default:
		log.Fatalf("unknown command: %s", command)
	}
}
