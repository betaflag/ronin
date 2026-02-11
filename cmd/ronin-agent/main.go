package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/betaflag/ronin/internal/agent"
)

var Version = "dev"

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "install":
			cmdInstall()
			return
		case "uninstall":
			cmdUninstall()
			return
		case "update":
			cmdUpdate()
			return
		}
	}

	agent.Version = Version

	// If flags are provided, run directly (for development/testing)
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	serverURL := fs.String("server", "", "WebSocket server URL")
	interval := fs.String("interval", "30s", "Heartbeat interval")
	token := fs.String("token", "", "Pre-shared authentication token")
	if err := fs.Parse(os.Args[1:]); err != nil {
		log.Fatal(err)
	}

	if *serverURL != "" {
		d, err := time.ParseDuration(*interval)
		if err != nil {
			log.Fatalf("invalid interval: %v", err)
		}
		ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
		defer stop()
		a := agent.New(*serverURL, d, *token)
		a.Run(ctx)
		return
	}

	// No flags: run as service (kardianos/service handles interactive vs managed)
	if err := agent.RunService(); err != nil {
		log.Fatal(err)
	}
}

func cmdInstall() {
	fs := flag.NewFlagSet("install", flag.ExitOnError)
	serverURL := fs.String("server", "", "WebSocket server URL (required)")
	interval := fs.String("interval", "", "Heartbeat interval (e.g., 15s)")
	token := fs.String("token", "", "Pre-shared authentication token")
	fs.Parse(os.Args[2:])

	if *serverURL == "" {
		fmt.Fprintln(os.Stderr, "error: --server flag is required")
		fs.Usage()
		os.Exit(1)
	}

	if err := agent.Install(*serverURL, *interval, *token); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func cmdUninstall() {
	if err := agent.Uninstall(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func cmdUpdate() {
	agent.Version = Version
	cfg, err := agent.LoadConfig()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error: no config file found (run 'install' first or provide --server)")
		os.Exit(1)
	}
	fmt.Printf("Current version: %s\n", Version)
	fmt.Printf("Connecting to %s...\n", cfg.Server)
	if err := agent.RequestUpdate(cfg.Server, Version, cfg.Token); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
