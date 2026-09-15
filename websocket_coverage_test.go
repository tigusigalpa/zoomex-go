package zoomex

import (
	"context"
	"crypto/tls"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestPrivateWebSocketSubscriptionsAndCallbacks(t *testing.T) {
	serverDone := make(chan struct{})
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
			t.Errorf("authentication operation = %q, want auth", auth.Op)
			return
		}
		if err := conn.WriteJSON(WSResponse{Success: true, Op: "auth"}); err != nil {
			t.Errorf("write auth response: %v", err)
			return
		}

		payloads := map[string]string{
			"order":     `[{"category":"linear","orderId":"order"}]`,
			"position":  `[{"category":"linear","symbol":"BTCUSDT"}]`,
			"execution": `[{"category":"linear","execId":"execution"}]`,
			"wallet":    `[{"accountType":"UNIFIED"}]`,
		}
		for range payloads {
			var subscription WSMessage
			if err := conn.ReadJSON(&subscription); err != nil {
				t.Errorf("read subscription: %v", err)
				return
			}
			if subscription.Op != "subscribe" || len(subscription.Args) != 1 {
				t.Errorf("subscription = %#v, want one subscribe topic", subscription)
				return
			}
			topic, ok := subscription.Args[0].(string)
			if !ok {
				t.Errorf("subscription topic type = %T, want string", subscription.Args[0])
				return
			}
			payload, ok := payloads[topic]
			if !ok {
				t.Errorf("unexpected subscription topic %q", topic)
				return
			}
			if err := conn.WriteJSON(WSResponse{Topic: topic, Data: []byte(payload)}); err != nil {
				t.Errorf("write %s update: %v", topic, err)
				return
			}
		}
		<-serverDone
	}))
	defer server.Close()

	ws := NewWebSocket(WithAPIKey("api-key"), WithSecretKey("secret-key"))
	ws.baseURL = "ws" + strings.TrimPrefix(server.URL, "http")

	orders := make(chan *OrderUpdateData, 1)
	positions := make(chan *PositionUpdateData, 1)
	executions := make(chan *ExecutionUpdateData, 1)
	wallets := make(chan *WalletUpdateData, 1)

	if err := ws.SubscribeOrder(func(update *OrderUpdateData) { orders <- update }); err != nil {
		t.Fatalf("SubscribeOrder() error = %v", err)
	}
	if err := ws.SubscribePosition(func(update *PositionUpdateData) { positions <- update }); err != nil {
		t.Fatalf("SubscribePosition() error = %v", err)
	}
	if err := ws.SubscribeExecution(func(update *ExecutionUpdateData) { executions <- update }); err != nil {
		t.Fatalf("SubscribeExecution() error = %v", err)
	}
	if err := ws.SubscribeWallet(func(update *WalletUpdateData) { wallets <- update }); err != nil {
		t.Fatalf("SubscribeWallet() error = %v", err)
	}

	select {
	case update := <-orders:
		if update.OrderID != "order" {
			t.Errorf("order ID = %q, want order", update.OrderID)
		}
	case <-time.After(time.Second):
		t.Fatal("did not receive order update")
	}
	select {
	case update := <-positions:
		if update.Symbol != "BTCUSDT" {
			t.Errorf("position symbol = %q, want BTCUSDT", update.Symbol)
		}
	case <-time.After(time.Second):
		t.Fatal("did not receive position update")
	}
	select {
	case update := <-executions:
		if update.ExecID != "execution" {
			t.Errorf("execution ID = %q, want execution", update.ExecID)
		}
	case <-time.After(time.Second):
		t.Fatal("did not receive execution update")
	}
	select {
	case update := <-wallets:
		if update.AccountType != AccountTypeUnified {
			t.Errorf("wallet account type = %q, want %q", update.AccountType, AccountTypeUnified)
		}
	case <-time.After(time.Second):
		t.Fatal("did not receive wallet update")
	}

	close(serverDone)
	if err := ws.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
}

func TestPublicWebSocketOrderbookSubscription(t *testing.T) {
	serverDone := make(chan struct{})
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v5/public/linear" {
			t.Errorf("path = %q, want /v5/public/linear", r.URL.Path)
			return
		}
		conn, err := testWebSocketUpgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Errorf("upgrade: %v", err)
			return
		}
		defer conn.Close()

		for i := 0; i < 2; i++ {
			var subscription WSMessage
			if err := conn.ReadJSON(&subscription); err != nil {
				t.Errorf("read subscription: %v", err)
				return
			}
			if subscription.Op != "subscribe" {
				t.Errorf("operation = %q, want subscribe", subscription.Op)
				return
			}
			if err := conn.WriteJSON(WSResponse{Topic: "orderbook.50.BTCUSDT", Data: []byte(`{"s":"BTCUSDT","b":[["1","2"]],"a":[["3","4"]],"u":1,"seq":1}`)}); err != nil {
				t.Errorf("write orderbook update: %v", err)
				return
			}
		}
		<-serverDone
	}))
	defer server.Close()
	useWebSocketTestDialer(t, server)

	ws := NewWebSocket()
	updates := make(chan *OrderbookData, 2)
	callback := func(update *OrderbookData) { updates <- update }

	if err := ws.SubscribeOrderbookWithCategory(CategoryLinear, "BTCUSDT", callback); err != nil {
		t.Fatalf("SubscribeOrderbookWithCategory() error = %v", err)
	}
	if err := ws.SubscribeOrderbook("BTCUSDT", callback); err != nil {
		t.Fatalf("SubscribeOrderbook() error = %v", err)
	}

	for i := 0; i < 2; i++ {
		select {
		case update := <-updates:
			if update.Symbol != "BTCUSDT" || update.UpdateID != 1 {
				t.Errorf("orderbook update = %#v, want BTCUSDT with update ID 1", update)
			}
		case <-time.After(time.Second):
			t.Fatal("did not receive orderbook update")
		}
	}

	ws.handlePublicMessage(&WSResponse{})
	close(serverDone)
	if err := ws.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
}

func TestWebSocketValidationErrors(t *testing.T) {
	ws := NewWebSocket()

	if err := ws.connectPrivate(); err == nil {
		t.Fatal("connectPrivate() error = nil, want missing-credentials error")
	}
	if err := ws.connectPublic(CategoryOption); err == nil {
		t.Fatal("connectPublic() error = nil, want unsupported-category error")
	}
	if err := ws.writePrivate(WSMessage{Op: "ping"}); err == nil {
		t.Fatal("writePrivate() error = nil, want disconnected error")
	}
	if err := ws.writePublic(WSMessage{Op: "ping"}); err == nil {
		t.Fatal("writePublic() error = nil, want disconnected error")
	}
	if err := ws.SubscribeOrder(nil); err == nil {
		t.Fatal("SubscribeOrder(nil) error = nil")
	}
	if err := ws.SubscribePosition(nil); err == nil {
		t.Fatal("SubscribePosition(nil) error = nil")
	}
	if err := ws.SubscribeExecution(nil); err == nil {
		t.Fatal("SubscribeExecution(nil) error = nil")
	}
	if err := ws.SubscribeWallet(nil); err == nil {
		t.Fatal("SubscribeWallet(nil) error = nil")
	}
	if err := ws.SubscribeOrderbookWithCategory(CategoryLinear, "", func(*OrderbookData) {}); err == nil {
		t.Fatal("SubscribeOrderbookWithCategory(empty symbol) error = nil")
	}
	if err := ws.SubscribeOrderbookWithCategory(CategoryLinear, "BTCUSDT", nil); err == nil {
		t.Fatal("SubscribeOrderbookWithCategory(nil callback) error = nil")
	}
	if err := ws.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
}

func useWebSocketTestDialer(t *testing.T, server *httptest.Server) {
	t.Helper()

	originalDialer := websocket.DefaultDialer
	dialer := *originalDialer
	dialer.TLSClientConfig = &tls.Config{InsecureSkipVerify: true} // #nosec G402 -- test server uses a self-signed certificate.
	dialer.NetDialContext = func(ctx context.Context, network, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, server.Listener.Addr().String())
	}
	websocket.DefaultDialer = &dialer
	t.Cleanup(func() { websocket.DefaultDialer = originalDialer })
}
