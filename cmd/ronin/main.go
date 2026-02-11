package main

import (
	"context"
	"flag"
	"log"
	"os/signal"
	"syscall"

	"github.com/betaflag/ronin/internal/server"
	"github.com/betaflag/ronin/internal/tui"
	tea "github.com/charmbracelet/bubbletea"
)

var Version = "dev"

func main() {
	token := flag.String("token", "", "Pre-shared token for agent authentication")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	srv := server.New("localhost:9090")
	srv.Token = *token
	srv.Version = Version

	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.Start(ctx)
	}()

	actions := tui.ServerActions{
		Dismiss: func(id string) { srv.Dismiss(id) },
		Rename:  func(id, name string) { srv.Registry.Rename(id, name) },
		PushUpdate: func(id string) {
			if srv.UpdateBinaryPath != "" {
				go srv.PushUpdate(id, srv.UpdateBinaryPath)
			}
		},
		OpenShell: func(agentID string) (int, error) { return srv.OpenShell(agentID) },
	}
	model := tui.NewModel(srv.Updates, srv.Events, actions, srv.Addr, Version)
	p := tea.NewProgram(model, tea.WithAltScreen())

	// Watcher: signal or server error → tell TUI to quit
	go func() {
		select {
		case <-ctx.Done():
		case err := <-errCh:
			if err != nil {
				log.Printf("server error: %v", err)
			}
		}
		p.Quit()
	}()

	if _, err := p.Run(); err != nil {
		log.Fatalf("tui error: %v", err)
	}
	srv.Shutdown()
}
