VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -ldflags "-X main.Version=$(VERSION)"

build-tui:
	go build $(LDFLAGS) -o bin/ronin ./cmd/ronin

build-agent-darwin-arm64:
	GOOS=darwin GOARCH=arm64 go build $(LDFLAGS) -o bin/ronin-agent-darwin-arm64 ./cmd/ronin-agent

build-agent-darwin-amd64:
	GOOS=darwin GOARCH=amd64 go build $(LDFLAGS) -o bin/ronin-agent-darwin-amd64 ./cmd/ronin-agent

build-agent-windows:
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o bin/ronin-agent-windows.exe ./cmd/ronin-agent

build-all: build-tui build-agent-darwin-arm64 build-agent-darwin-amd64 build-agent-windows
