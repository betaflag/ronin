package agent

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/betaflag/ronin/internal/protocol"
	"github.com/creack/pty"
	gossh "github.com/gliderlabs/ssh"
	"github.com/gorilla/websocket"
	cryptossh "golang.org/x/crypto/ssh"
)

func defaultShell() string {
	switch runtime.GOOS {
	case "darwin":
		return "/bin/zsh"
	case "windows":
		return "powershell.exe"
	default:
		return "/bin/bash"
	}
}

func deriveTunnelURL(serverURL, tunnelID string) string {
	base := strings.TrimSuffix(serverURL, "/ws")
	return fmt.Sprintf("%s/ws/tunnel?id=%s", base, tunnelID)
}

func (a *Agent) openTunnel(ctx context.Context, primaryConn *websocket.Conn, tunnelID string) {
	log.Printf("shell: opening tunnel %s", tunnelID)

	// Start embedded SSH server on a random local port
	sshListener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Printf("shell: failed to listen: %v", err)
		return
	}
	defer sshListener.Close()

	hostKey, err := generateHostKey()
	if err != nil {
		log.Printf("shell: failed to generate host key: %v", err)
		return
	}

	sshSrv := &gossh.Server{
		Handler: func(s gossh.Session) {
			handleSSHSession(s)
		},
	}
	sshSrv.AddHostKey(hostKey)

	sshDone := make(chan struct{})
	go func() {
		defer close(sshDone)
		sshSrv.Serve(sshListener)
	}()

	// Dial tunnel WebSocket
	tunnelURL := deriveTunnelURL(a.ServerURL, tunnelID)
	tunnelConn, _, err := websocket.DefaultDialer.Dial(tunnelURL, a.authHeader())
	if err != nil {
		log.Printf("shell: failed to dial tunnel WS: %v", err)
		sshListener.Close()
		return
	}
	defer tunnelConn.Close()

	// Send shell.ready on primary connection
	a.sendShellReady(primaryConn, tunnelID)

	// Connect to our own local SSH server
	sshAddr := sshListener.Addr().String()
	sshConn, err := net.Dial("tcp", sshAddr)
	if err != nil {
		log.Printf("shell: failed to connect to local SSH: %v", err)
		return
	}
	defer sshConn.Close()

	log.Printf("shell: bridge started (tunnel WS <-> local SSH %s)", sshAddr)

	// Bidirectional copy between tunnel WS and local SSH connection
	done := make(chan struct{}, 2)

	// WS → SSH
	go func() {
		defer func() { done <- struct{}{} }()
		for {
			_, data, err := tunnelConn.ReadMessage()
			if err != nil {
				log.Printf("shell: WS→SSH read error: %v", err)
				return
			}
			if _, err := sshConn.Write(data); err != nil {
				log.Printf("shell: WS→SSH write error: %v", err)
				return
			}
		}
	}()

	// SSH → WS
	go func() {
		defer func() { done <- struct{}{} }()
		buf := make([]byte, 32*1024)
		for {
			n, err := sshConn.Read(buf)
			if n > 0 {
				if werr := tunnelConn.WriteMessage(websocket.BinaryMessage, buf[:n]); werr != nil {
					log.Printf("shell: SSH→WS write error: %v", werr)
					return
				}
			}
			if err != nil {
				log.Printf("shell: SSH→WS read error: %v", err)
				return
			}
		}
	}()

	<-done

	log.Printf("shell: tunnel %s bridge closed", tunnelID)
	sshListener.Close()
	<-sshDone
	log.Printf("shell: tunnel %s fully closed", tunnelID)
}

func (a *Agent) sendShellReady(conn *websocket.Conn, tunnelID string) {
	env, err := protocol.NewEnvelope(protocol.TypeShellReady, a.ID, protocol.ShellReadyPayload{
		TunnelID: tunnelID,
	})
	if err != nil {
		log.Printf("shell: failed to create shell.ready envelope: %v", err)
		return
	}
	data, err := json.Marshal(env)
	if err != nil {
		return
	}
	a.writeMsg(conn, websocket.TextMessage, data)
}

func handleSSHSession(s gossh.Session) {
	ptyReq, winCh, isPty := s.Pty()
	if !isPty {
		log.Printf("shell: session rejected (no PTY)")
		io.WriteString(s, "PTY required\n")
		s.Exit(1)
		return
	}

	shell := defaultShell()
	log.Printf("shell: starting %s (term=%s, size=%dx%d)", shell, ptyReq.Term, ptyReq.Window.Width, ptyReq.Window.Height)

	cmd := exec.Command(shell)

	term := ptyReq.Term
	if term == "" {
		term = "xterm-256color"
	}
	home, _ := os.UserHomeDir()
	user := os.Getenv("USER")
	cmd.Env = []string{
		"TERM=" + term,
		"HOME=" + home,
		"USER=" + user,
		"LOGNAME=" + user,
		"SHELL=" + shell,
		"PATH=/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin",
		"LANG=" + os.Getenv("LANG"),
	}
	cmd.Dir = home

	ptmx, err := pty.StartWithSize(cmd, &pty.Winsize{
		Rows: uint16(ptyReq.Window.Height),
		Cols: uint16(ptyReq.Window.Width),
	})
	if err != nil {
		log.Printf("shell: failed to start: %v", err)
		io.WriteString(s, fmt.Sprintf("failed to start shell: %v\n", err))
		s.Exit(1)
		return
	}
	defer ptmx.Close()
	log.Printf("shell: started pid=%d", cmd.Process.Pid)

	go func() {
		for win := range winCh {
			pty.Setsize(ptmx, &pty.Winsize{
				Rows: uint16(win.Height),
				Cols: uint16(win.Width),
			})
		}
	}()

	done := make(chan struct{}, 2)
	go func() {
		defer func() { done <- struct{}{} }()
		n, err := io.Copy(ptmx, s)
		log.Printf("shell: SSH→PTY done (%d bytes, err=%v)", n, err)
	}()
	go func() {
		defer func() { done <- struct{}{} }()
		n, err := io.Copy(s, ptmx)
		log.Printf("shell: PTY→SSH done (%d bytes, err=%v)", n, err)
	}()

	<-done
	cmd.Wait()
	log.Printf("shell: session ended (pid=%d)", cmd.Process.Pid)
}

func generateHostKey() (gossh.Signer, error) {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	signer, err := cryptossh.NewSignerFromKey(priv)
	if err != nil {
		return nil, err
	}
	return signer, nil
}
