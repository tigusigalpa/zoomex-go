package zoomex

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// MainnetWebSocketURL and TestnetWebSocketURL are the private WebSocket
// endpoints. The remaining constants provide public WebSocket endpoints by
// environment and market category.
const (
	MainnetWebSocketURL = "wss://stream.zoomex.com/v3/private"
	TestnetWebSocketURL = "wss://stream-testnet.zoomex.com/v3/private"

	MainnetPublicWebSocketSpotURL    = "wss://stream.zoomex.com/v5/public/spot"
	MainnetPublicWebSocketLinearURL  = "wss://stream.zoomex.com/v5/public/linear"
	MainnetPublicWebSocketInverseURL = "wss://stream.zoomex.com/v5/public/inverse"
	TestnetPublicWebSocketSpotURL    = "wss://stream-testnet.zoomex.com/v5/public/spot"
	TestnetPublicWebSocketLinearURL  = "wss://stream-testnet.zoomex.com/v5/public/linear"
	TestnetPublicWebSocketInverseURL = "wss://stream-testnet.zoomex.com/v5/public/inverse"

	// PublicWebSocketURL is kept for source compatibility and defaults to linear.
	// Use SubscribeOrderbookWithCategory for spot or inverse markets.
	PublicWebSocketURL        = MainnetPublicWebSocketLinearURL
	TestnetPublicWebSocketURL = TestnetPublicWebSocketLinearURL
)

// WebSocket manages Zoomex public and private WebSocket subscriptions.
type WebSocket struct {
	apiKey    string
	secretKey string
	baseURL   string
	publicURL string

	privateConn *websocket.Conn
	publicConn  *websocket.Conn

	mu             sync.RWMutex
	privateWriteMu sync.Mutex
	publicWriteMu  sync.Mutex
	privateTopics  map[string]struct{}
	publicTopics   map[string]struct{}
	publicCategory Category
	authenticated  bool

	onOrderUpdate     func(*OrderUpdateData)
	onPositionUpdate  func(*PositionUpdateData)
	onExecutionUpdate func(*ExecutionUpdateData)
	onWalletUpdate    func(*WalletUpdateData)
	onOrderbookUpdate func(*OrderbookData)
}

// WSMessage is a command sent to the Zoomex WebSocket API.
type WSMessage struct {
	Op   string        `json:"op"`
	Args []interface{} `json:"args,omitempty"`
	Req  string        `json:"req_id,omitempty"`
}

// WSResponse is a message received from the Zoomex WebSocket API.
type WSResponse struct {
	Success bool            `json:"success"`
	RetMsg  string          `json:"ret_msg"`
	ConnID  string          `json:"conn_id"`
	Op      string          `json:"op"`
	Data    json.RawMessage `json:"data,omitempty"`
	Topic   string          `json:"topic,omitempty"`
	Type    string          `json:"type,omitempty"`
}

// OrderUpdateData describes a private order-stream update.
type OrderUpdateData struct {
	Category    Category    `json:"category"`
	OrderID     string      `json:"orderId"`
	OrderLinkID string      `json:"orderLinkId"`
	Symbol      string      `json:"symbol"`
	Price       string      `json:"price"`
	Qty         string      `json:"qty"`
	Side        OrderSide   `json:"side"`
	OrderStatus OrderStatus `json:"orderStatus"`
	OrderType   OrderType   `json:"orderType"`
	CreatedTime string      `json:"createdTime"`
	UpdatedTime string      `json:"updatedTime"`
}

// PositionUpdateData describes a private position-stream update.
type PositionUpdateData struct {
	Category       Category `json:"category"`
	Symbol         string   `json:"symbol"`
	Side           string   `json:"side"`
	Size           string   `json:"size"`
	PositionValue  string   `json:"positionValue"`
	EntryPrice     string   `json:"entryPrice"`
	MarkPrice      string   `json:"markPrice"`
	LiqPrice       string   `json:"liqPrice"`
	UnrealisedPnl  string   `json:"unrealisedPnl"`
	CumRealisedPnl string   `json:"cumRealisedPnl"`
	CreatedTime    string   `json:"createdTime"`
	UpdatedTime    string   `json:"updatedTime"`
}

// ExecutionUpdateData describes a private execution-stream update.
type ExecutionUpdateData struct {
	Category    Category  `json:"category"`
	Symbol      string    `json:"symbol"`
	ExecID      string    `json:"execId"`
	OrderID     string    `json:"orderId"`
	OrderLinkID string    `json:"orderLinkId"`
	Side        OrderSide `json:"side"`
	ExecPrice   string    `json:"execPrice"`
	ExecQty     string    `json:"execQty"`
	ExecType    string    `json:"execType"`
	ExecValue   string    `json:"execValue"`
	ExecTime    string    `json:"execTime"`
	ExecFee     string    `json:"execFee"`
	IsMaker     bool      `json:"isMaker"`
}

// WalletUpdateData describes a private wallet-stream update.
type WalletUpdateData struct {
	AccountType            AccountType   `json:"accountType"`
	AccountIMRate          string        `json:"accountIMRate"`
	AccountMMRate          string        `json:"accountMMRate"`
	TotalEquity            string        `json:"totalEquity"`
	TotalWalletBalance     string        `json:"totalWalletBalance"`
	TotalMarginBalance     string        `json:"totalMarginBalance"`
	TotalAvailableBalance  string        `json:"totalAvailableBalance"`
	TotalPerpUPL           string        `json:"totalPerpUPL"`
	TotalInitialMargin     string        `json:"totalInitialMargin"`
	TotalMaintenanceMargin string        `json:"totalMaintenanceMargin"`
	Coin                   []CoinBalance `json:"coin"`
}

// OrderbookData describes a public orderbook-stream update.
type OrderbookData struct {
	Symbol   string     `json:"s"`
	Bids     [][]string `json:"b"`
	Asks     [][]string `json:"a"`
	UpdateID int64      `json:"u"`
	Seq      int64      `json:"seq"`
}

// NewWebSocket creates a WebSocket configured with the supplied client options.
func NewWebSocket(options ...ClientOption) *WebSocket {
	ws := &WebSocket{
		baseURL:       MainnetWebSocketURL,
		publicURL:     PublicWebSocketURL,
		privateTopics: make(map[string]struct{}),
		publicTopics:  make(map[string]struct{}),
	}

	client := &Client{}
	for _, option := range options {
		option(client)
	}

	ws.apiKey = client.apiKey
	ws.secretKey = client.secretKey

	if client.baseURL == TestnetBaseURL {
		ws.baseURL = TestnetWebSocketURL
		ws.publicURL = TestnetPublicWebSocketURL
	}

	return ws
}

func (ws *WebSocket) generateAuthSignature() (int64, string) {
	expires := time.Now().UnixMilli() + 10000
	message := fmt.Sprintf("GET/realtime%d", expires)
	h := hmac.New(sha256.New, []byte(ws.secretKey))
	h.Write([]byte(message))
	signature := hex.EncodeToString(h.Sum(nil))
	return expires, signature
}

func (ws *WebSocket) connectPrivate() error {
	ws.mu.Lock()
	defer ws.mu.Unlock()

	if ws.privateConn != nil {
		return nil
	}
	if ws.apiKey == "" || ws.secretKey == "" {
		return fmt.Errorf("Zoomex API key and secret key are required for private WebSocket topics")
	}

	conn, _, err := websocket.DefaultDialer.Dial(ws.baseURL, nil)
	if err != nil {
		return fmt.Errorf("failed to connect to private websocket: %w", err)
	}

	expires, signature := ws.generateAuthSignature()
	authMsg := WSMessage{
		Op:   "auth",
		Args: []interface{}{ws.apiKey, expires, signature},
	}

	if err := conn.WriteJSON(authMsg); err != nil {
		conn.Close()
		return fmt.Errorf("failed to send auth message: %w", err)
	}

	if err := conn.SetReadDeadline(time.Now().Add(10 * time.Second)); err != nil {
		conn.Close()
		return fmt.Errorf("failed to set authentication deadline: %w", err)
	}
	var authResp WSResponse
	if err := conn.ReadJSON(&authResp); err != nil {
		conn.Close()
		return fmt.Errorf("failed to read authentication response: %w", err)
	}
	if err := conn.SetReadDeadline(time.Time{}); err != nil {
		conn.Close()
		return fmt.Errorf("failed to clear authentication deadline: %w", err)
	}
	if authResp.Op != "auth" || !authResp.Success {
		conn.Close()
		return fmt.Errorf("private websocket authentication failed: %s", authResp.RetMsg)
	}

	ws.privateConn = conn
	ws.authenticated = true
	for topic := range ws.privateTopics {
		if err := conn.WriteJSON(WSMessage{Op: "subscribe", Args: []interface{}{topic}}); err != nil {
			ws.privateConn = nil
			ws.authenticated = false
			conn.Close()
			return fmt.Errorf("failed to restore private websocket subscription: %w", err)
		}
	}

	go ws.readPrivateMessages(conn)
	go ws.pingPrivate(conn)

	return nil
}

func (ws *WebSocket) connectPublic(category Category) error {
	ws.mu.Lock()
	defer ws.mu.Unlock()

	if ws.publicConn != nil {
		if ws.publicCategory != category {
			return fmt.Errorf("public websocket is already connected for %q; create a separate WebSocket for %q", ws.publicCategory, category)
		}
		return nil
	}
	publicURL, err := ws.publicWebSocketURL(category)
	if err != nil {
		return err
	}

	conn, _, err := websocket.DefaultDialer.Dial(publicURL, nil)
	if err != nil {
		return fmt.Errorf("failed to connect to public websocket: %w", err)
	}

	ws.publicConn = conn
	ws.publicCategory = category
	for topic := range ws.publicTopics {
		if err := conn.WriteJSON(WSMessage{Op: "subscribe", Args: []interface{}{topic}}); err != nil {
			ws.publicConn = nil
			conn.Close()
			return fmt.Errorf("failed to restore public websocket subscription: %w", err)
		}
	}

	go ws.readPublicMessages(conn)
	go ws.pingPublic(conn)

	return nil
}

func (ws *WebSocket) publicWebSocketURL(category Category) (string, error) {
	testnet := ws.baseURL == TestnetWebSocketURL
	switch category {
	case CategorySpot:
		if testnet {
			return TestnetPublicWebSocketSpotURL, nil
		}
		return MainnetPublicWebSocketSpotURL, nil
	case CategoryLinear:
		if testnet {
			return TestnetPublicWebSocketLinearURL, nil
		}
		return MainnetPublicWebSocketLinearURL, nil
	case CategoryInverse:
		if testnet {
			return TestnetPublicWebSocketInverseURL, nil
		}
		return MainnetPublicWebSocketInverseURL, nil
	default:
		return "", fmt.Errorf("unsupported public websocket category %q", category)
	}
}

func (ws *WebSocket) readPrivateMessages(conn *websocket.Conn) {
	for {
		var msg WSResponse
		if err := conn.ReadJSON(&msg); err != nil {
			ws.markPrivateDisconnected(conn)
			return
		}

		ws.handlePrivateMessage(&msg)
	}
}

func (ws *WebSocket) readPublicMessages(conn *websocket.Conn) {
	for {
		var msg WSResponse
		if err := conn.ReadJSON(&msg); err != nil {
			ws.markPublicDisconnected(conn)
			return
		}

		ws.handlePublicMessage(&msg)
	}
}

func (ws *WebSocket) markPrivateDisconnected(conn *websocket.Conn) {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	if ws.privateConn == conn {
		ws.privateConn = nil
		ws.authenticated = false
	}
}

func (ws *WebSocket) markPublicDisconnected(conn *websocket.Conn) {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	if ws.publicConn == conn {
		ws.publicConn = nil
	}
}

func (ws *WebSocket) handlePrivateMessage(msg *WSResponse) {
	switch {
	case msg.Topic == "order":
		ws.mu.RLock()
		callback := ws.onOrderUpdate
		ws.mu.RUnlock()
		if callback == nil {
			return
		}
		var data []OrderUpdateData
		if err := json.Unmarshal(msg.Data, &data); err == nil {
			for i := range data {
				callback(&data[i])
			}
		}
	case msg.Topic == "position":
		ws.mu.RLock()
		callback := ws.onPositionUpdate
		ws.mu.RUnlock()
		if callback == nil {
			return
		}
		var data []PositionUpdateData
		if err := json.Unmarshal(msg.Data, &data); err == nil {
			for i := range data {
				callback(&data[i])
			}
		}
	case msg.Topic == "execution":
		ws.mu.RLock()
		callback := ws.onExecutionUpdate
		ws.mu.RUnlock()
		if callback == nil {
			return
		}
		var data []ExecutionUpdateData
		if err := json.Unmarshal(msg.Data, &data); err == nil {
			for i := range data {
				callback(&data[i])
			}
		}
	case msg.Topic == "wallet":
		ws.mu.RLock()
		callback := ws.onWalletUpdate
		ws.mu.RUnlock()
		if callback == nil {
			return
		}
		var data []WalletUpdateData
		if err := json.Unmarshal(msg.Data, &data); err == nil {
			for i := range data {
				callback(&data[i])
			}
		}
	}
}

func (ws *WebSocket) handlePublicMessage(msg *WSResponse) {
	if msg.Topic == "" {
		return
	}

	ws.mu.RLock()
	callback := ws.onOrderbookUpdate
	ws.mu.RUnlock()
	if callback == nil {
		return
	}
	var data OrderbookData
	if err := json.Unmarshal(msg.Data, &data); err == nil {
		callback(&data)
	}
}

func (ws *WebSocket) writePrivate(msg WSMessage) error {
	ws.mu.RLock()
	conn := ws.privateConn
	ws.mu.RUnlock()
	return ws.writePrivateTo(conn, msg)
}

func (ws *WebSocket) writePrivateTo(conn *websocket.Conn, msg WSMessage) error {
	ws.privateWriteMu.Lock()
	defer ws.privateWriteMu.Unlock()
	ws.mu.RLock()
	defer ws.mu.RUnlock()
	if conn == nil || ws.privateConn != conn {
		return fmt.Errorf("private websocket is not connected")
	}
	return conn.WriteJSON(msg)
}

func (ws *WebSocket) writePublic(msg WSMessage) error {
	ws.mu.RLock()
	conn := ws.publicConn
	ws.mu.RUnlock()
	return ws.writePublicTo(conn, msg)
}

func (ws *WebSocket) writePublicTo(conn *websocket.Conn, msg WSMessage) error {
	ws.publicWriteMu.Lock()
	defer ws.publicWriteMu.Unlock()
	ws.mu.RLock()
	defer ws.mu.RUnlock()
	if conn == nil || ws.publicConn != conn {
		return fmt.Errorf("public websocket is not connected")
	}
	return conn.WriteJSON(msg)
}

func (ws *WebSocket) pingPrivate(conn *websocket.Conn) {
	ticker := time.NewTicker(20 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		if err := ws.writePrivateTo(conn, WSMessage{Op: "ping"}); err != nil {
			return
		}
	}
}

func (ws *WebSocket) pingPublic(conn *websocket.Conn) {
	ticker := time.NewTicker(20 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		if err := ws.writePublicTo(conn, WSMessage{Op: "ping"}); err != nil {
			return
		}
	}
}

// SubscribeOrder subscribes to private order updates.
func (ws *WebSocket) SubscribeOrder(callback func(*OrderUpdateData)) error {
	if callback == nil {
		return fmt.Errorf("order callback must not be nil")
	}
	ws.mu.Lock()
	ws.onOrderUpdate = callback
	ws.mu.Unlock()
	return ws.subscribePrivate("order")
}

// SubscribePosition subscribes to private position updates.
func (ws *WebSocket) SubscribePosition(callback func(*PositionUpdateData)) error {
	if callback == nil {
		return fmt.Errorf("position callback must not be nil")
	}
	ws.mu.Lock()
	ws.onPositionUpdate = callback
	ws.mu.Unlock()
	return ws.subscribePrivate("position")
}

// SubscribeExecution subscribes to private execution updates.
func (ws *WebSocket) SubscribeExecution(callback func(*ExecutionUpdateData)) error {
	if callback == nil {
		return fmt.Errorf("execution callback must not be nil")
	}
	ws.mu.Lock()
	ws.onExecutionUpdate = callback
	ws.mu.Unlock()
	return ws.subscribePrivate("execution")
}

// SubscribeWallet subscribes to private wallet updates.
func (ws *WebSocket) SubscribeWallet(callback func(*WalletUpdateData)) error {
	if callback == nil {
		return fmt.Errorf("wallet callback must not be nil")
	}
	ws.mu.Lock()
	ws.onWalletUpdate = callback
	ws.mu.Unlock()
	return ws.subscribePrivate("wallet")
}

func (ws *WebSocket) subscribePrivate(topic string) error {
	if err := ws.connectPrivate(); err != nil {
		return err
	}
	if err := ws.writePrivate(WSMessage{Op: "subscribe", Args: []interface{}{topic}}); err != nil {
		return err
	}
	ws.mu.Lock()
	ws.privateTopics[topic] = struct{}{}
	ws.mu.Unlock()
	return nil
}

// SubscribeOrderbook subscribes to a linear orderbook. Use
// SubscribeOrderbookWithCategory for spot or inverse markets.
func (ws *WebSocket) SubscribeOrderbook(symbol string, callback func(*OrderbookData)) error {
	return ws.SubscribeOrderbookWithCategory(CategoryLinear, symbol, callback)
}

// SubscribeOrderbookWithCategory subscribes to an orderbook for a market category and symbol.
func (ws *WebSocket) SubscribeOrderbookWithCategory(category Category, symbol string, callback func(*OrderbookData)) error {
	if symbol == "" {
		return fmt.Errorf("orderbook symbol must not be empty")
	}
	if callback == nil {
		return fmt.Errorf("orderbook callback must not be nil")
	}
	ws.mu.Lock()
	ws.onOrderbookUpdate = callback
	ws.mu.Unlock()
	if err := ws.connectPublic(category); err != nil {
		return err
	}

	topic := fmt.Sprintf("orderbook.50.%s", symbol)
	if err := ws.writePublic(WSMessage{Op: "subscribe", Args: []interface{}{topic}}); err != nil {
		return err
	}
	ws.mu.Lock()
	ws.publicTopics[topic] = struct{}{}
	ws.mu.Unlock()
	return nil
}

// Close closes all active private and public WebSocket connections.
func (ws *WebSocket) Close() error {
	ws.privateWriteMu.Lock()
	ws.publicWriteMu.Lock()
	defer ws.publicWriteMu.Unlock()
	defer ws.privateWriteMu.Unlock()
	ws.mu.Lock()
	defer ws.mu.Unlock()

	var errs []error

	if ws.privateConn != nil {
		if err := ws.privateConn.Close(); err != nil {
			errs = append(errs, err)
		}
		ws.privateConn = nil
	}

	if ws.publicConn != nil {
		if err := ws.publicConn.Close(); err != nil {
			errs = append(errs, err)
		}
		ws.publicConn = nil
	}

	if len(errs) > 0 {
		return fmt.Errorf("errors closing websocket connections: %v", errs)
	}

	return nil
}
