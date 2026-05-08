package main

import (
	"flag"
	"fmt"
	"log"
	"os"
)

// version is overridden at build time:
// go build -ldflags "-X main.version=v0.1.0"
var version = "dev"

func main() {
	showVersion := flag.Bool("version", false, "Print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Printf("FeedMind %s\n", version)
		os.Exit(0)
	}

	log.Printf("FeedMind %s starting...", version)
	log.Println("Available commands: run | serve | fetch | summarize | notify")
	log.Println("Run 'feedmind --help' for usage.")
}
