package zoomex

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/websocket"
)

var testWebSocketUpgrader = websocket.Upgrader{
	CheckOrigin: func(*http.Request) bool { return true },
}

func TestConnectPrivateWaitsForSuccessfulAuthentication(t *testing.T) {
	done := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := testWebSocketUpgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Errorf("upgrade: %v", err)
			return
		}
		defer conn.Close()

		var auth WSMessage
		if err := conn.ReadJSON(&auth); err != nil {
			t.Errorf("read auth: %v", err)
			return
		}
		if auth.Op != "auth" {
			t.Errorf("auth operation = %q, want auth", auth.Op)
		}
		if err := conn.WriteJSON(WSResponse{Success: true, Op: "auth"}); err != nil {
			t.Errorf("write auth response: %v", err)
			return
		}
		<-done
	}))
	defer server.Close()

	ws := NewWebSocket(WithAPIKey("api-key"), WithSecretKey("secret-key"))
	ws.baseURL = "ws" + strings.TrimPrefix(server.URL, "http")
	if err := ws.connectPrivate(); err != nil {
		t.Fatalf("connectPrivate() error = %v", err)
	}
	if !ws.authenticated {
		t.Fatal("authenticated = false, want true")
	}

	close(done)
	if err := ws.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
}

func TestConnectPrivateRejectsFailedAuthentication(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := testWebSocketUpgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Errorf("upgrade: %v", err)
			return
		}
		defer conn.Close()

		var auth WSMessage
		if err := conn.ReadJSON(&auth); err != nil {
			t.Errorf("read auth: %v", err)
			return
		}
		_ = conn.WriteJSON(WSResponse{Success: false, Op: "auth", RetMsg: "invalid key"})
	}))
	defer server.Close()

	ws := NewWebSocket(WithAPIKey("api-key"), WithSecretKey("secret-key"))
	ws.baseURL = "ws" + strings.TrimPrefix(server.URL, "http")
	if err := ws.connectPrivate(); err == nil {
		t.Fatal("connectPrivate() error = nil, want authentication failure")
	}
	if ws.authenticated || ws.privateConn != nil {
		t.Fatal("failed authentication left the websocket connected")
	}
}
