package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/Darknight92228/vibeconde/internal/config"
	"github.com/Darknight92228/vibeconde/internal/daemon"
)

var (
	version     = "dev"
	showVersion = flag.Bool("version", false, "Show version and exit")
)

func main() {
	configPath := flag.String("config", "", "Path to config file (unused; reserved for future override)")
	flag.Parse()
	_ = configPath

	if *showVersion {
		fmt.Printf("vibeconded version %s\n", version)
		os.Exit(0)
	}

	// Set up logging
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)
	log.SetPrefix("[vibeconded] ")

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Set version for daemon
	daemon.Version = version

	// Create and run daemon
	d := daemon.New(cfg)
	if err := d.Run(); err != nil {
		log.Fatalf("Daemon error: %v", err)
	}
}
