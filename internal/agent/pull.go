package agent

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/betaflag/ronin/internal/protocol"
	"github.com/gorilla/websocket"
)

func RequestUpdate(serverURL string, version string, token string) error {
	var header http.Header
	if token != "" {
		header = http.Header{"Authorization": {"Bearer " + token}}
	}
	conn, _, err := websocket.DefaultDialer.Dial(serverURL, header)
	if err != nil {
		return fmt.Errorf("connect: %w", err)
	}
	defer conn.Close()

	// Send update.request with current version
	env, err := protocol.NewEnvelope(protocol.TypeUpdateRequest, LoadOrCreateID(), protocol.UpdateRequestPayload{
		Version: version,
	})
	if err != nil {
		return fmt.Errorf("create envelope: %w", err)
	}
	data, err := json.Marshal(env)
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}
	if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
		return fmt.Errorf("send: %w", err)
	}

	// Wait for response with timeout
	conn.SetReadDeadline(time.Now().Add(60 * time.Second))

	expectBinary := false
	for {
		msgType, msg, err := conn.ReadMessage()
		if err != nil {
			return fmt.Errorf("read: %w", err)
		}

		if expectBinary && msgType == websocket.BinaryMessage {
			fmt.Println("Updating...")
			if err := ApplyUpdate(msg); err != nil {
				return fmt.Errorf("apply: %w", err)
			}
			return nil // unreachable after os.Exit
		}

		if msgType == websocket.TextMessage {
			var env protocol.Envelope
			if err := json.Unmarshal(msg, &env); err != nil {
				log.Printf("invalid response: %v", err)
				continue
			}
			switch env.Type {
			case protocol.TypeUpdateStart:
				fmt.Println("Update available, downloading...")
				expectBinary = true
			case protocol.TypeUpdateNone:
				fmt.Println("Already up to date.")
				return nil
			}
		}
	}
}
