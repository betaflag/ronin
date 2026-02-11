package agent

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"

	"github.com/kardianos/service"
)

type program struct {
	agent  *Agent
	cancel context.CancelFunc
}

func (p *program) Start(s service.Service) error {
	cfg, err := LoadConfig()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	p.agent = New(cfg.Server, cfg.IntervalDuration(), cfg.Token)
	ctx, cancel := context.WithCancel(context.Background())
	p.cancel = cancel
	go p.agent.Run(ctx)
	return nil
}

func (p *program) Stop(s service.Service) error {
	if p.cancel != nil {
		p.cancel()
	}
	return nil
}

func ServiceConfig() *service.Config {
	return &service.Config{
		Name:        "ronin-agent",
		DisplayName: "Ronin Agent",
		Description: "Ronin remote monitoring agent",
		Option: service.KeyValue{
			"KeepAlive": true,
		},
	}
}

func installPath() string {
	if runtime.GOOS == "windows" {
		return filepath.Join(os.Getenv("ProgramFiles"), "ronin-agent", "ronin-agent.exe")
	}
	return "/usr/local/bin/ronin-agent"
}

func copyBinary(dst string) error {
	src, err := os.Executable()
	if err != nil {
		return err
	}
	src, err = filepath.EvalSymlinks(src)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}

	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0755)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	return err
}

func Install(serverURL string, interval string, token string) error {
	// Write config file
	cfg := &Config{Server: serverURL}
	if interval != "" {
		cfg.Interval = interval
	}
	if token != "" {
		cfg.Token = token
	}
	if err := WriteConfig(cfg); err != nil {
		return fmt.Errorf("write config: %w", err)
	}

	// Copy binary to install path
	dst := installPath()
	if err := copyBinary(dst); err != nil {
		return fmt.Errorf("copy binary: %w", err)
	}

	// Update service config to point to installed binary
	svcCfg := ServiceConfig()
	svcCfg.Executable = dst

	s, err := service.New(&program{}, svcCfg)
	if err != nil {
		return fmt.Errorf("create service: %w", err)
	}

	// Install and start
	if err := s.Install(); err != nil {
		return fmt.Errorf("install service: %w", err)
	}
	if err := s.Start(); err != nil {
		return fmt.Errorf("start service: %w", err)
	}

	fmt.Printf("Service installed and started\n")
	fmt.Printf("  Binary:  %s\n", dst)
	fmt.Printf("  Config:  %s\n", ConfigPath())
	return nil
}

func Uninstall() error {
	svcCfg := ServiceConfig()
	svcCfg.Executable = installPath()

	s, err := service.New(&program{}, svcCfg)
	if err != nil {
		return fmt.Errorf("create service: %w", err)
	}

	// Stop and uninstall service
	_ = s.Stop() // ignore error if not running
	if err := s.Uninstall(); err != nil {
		return fmt.Errorf("uninstall service: %w", err)
	}

	// Remove config file and directory
	configPath := ConfigPath()
	os.Remove(configPath)
	os.Remove(filepath.Dir(configPath))

	// Remove installed binary
	binPath := installPath()
	os.Remove(binPath)
	os.Remove(filepath.Dir(binPath))

	fmt.Println("Service uninstalled and files removed")
	return nil
}

func RunService() error {
	svcCfg := ServiceConfig()
	s, err := service.New(&program{}, svcCfg)
	if err != nil {
		return err
	}
	return s.Run()
}
