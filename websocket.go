package zoomex

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	MainnetWebSocketURL = "wss://stream.zoomex.com/v3/private"
	TestnetWebSocketURL = "wss://stream-testnet.zoomex.com/v3/private"
	PublicWebSocketURL  = "wss://stream.zoomex.com/v3/public"
	TestnetPublicWebSocketURL = "wss://stream-testnet.zoomex.com/v3/public"
)

type WebSocket struct {
	apiKey    string
	secretKey string
	baseURL   string
	publicURL string
	
	privateConn *websocket.Conn
	publicConn  *websocket.Conn
	
	mu              sync.RWMutex
	subscriptions   map[string]interface{}
	authenticated   bool
	
	onOrderUpdate     func(*OrderUpdateData)
	onPositionUpdate  func(*PositionUpdateData)
	onExecutionUpdate func(*ExecutionUpdateData)
	onWalletUpdate    func(*WalletUpdateData)
	onOrderbookUpdate func(*OrderbookData)
}

type WSMessage struct {
	Op   string          `json:"op"`
	Args []interface{}   `json:"args,omitempty"`
	Req  string          `json:"req_id,omitempty"`
}

type WSResponse struct {
	Success bool            `json:"success"`
	RetMsg  string          `json:"ret_msg"`
	ConnID  string          `json:"conn_id"`
	Op      string          `json:"op"`
	Data    json.RawMessage `json:"data,omitempty"`
	Topic   string          `json:"topic,omitempty"`
	Type    string          `json:"type,omitempty"`
}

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

type WalletUpdateData struct {
	AccountType        AccountType   `json:"accountType"`
	AccountIMRate      string        `json:"accountIMRate"`
	AccountMMRate      string        `json:"accountMMRate"`
	TotalEquity        string        `json:"totalEquity"`
	TotalWalletBalance string        `json:"totalWalletBalance"`
	TotalMarginBalance string        `json:"totalMarginBalance"`
	TotalAvailableBalance string     `json:"totalAvailableBalance"`
	TotalPerpUPL       string        `json:"totalPerpUPL"`
	TotalInitialMargin string        `json:"totalInitialMargin"`
	TotalMaintenanceMargin string    `json:"totalMaintenanceMargin"`
	Coin               []CoinBalance `json:"coin"`
}

type OrderbookData struct {
	Symbol    string     `json:"s"`
	Bids      [][]string `json:"b"`
	Asks      [][]string `json:"a"`
	UpdateID  int64      `json:"u"`
	Seq       int64      `json:"seq"`
}

func NewWebSocket(options ...ClientOption) *WebSocket {
	ws := &WebSocket{
		baseURL:       MainnetWebSocketURL,
		publicURL:     PublicWebSocketURL,
		subscriptions: make(map[string]interface{}),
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

	conn, _, err := websocket.DefaultDialer.Dial(ws.baseURL, nil)
	if err != nil {
		return fmt.Errorf("failed to connect to private websocket: %w", err)
	}

	ws.privateConn = conn

	expires, signature := ws.generateAuthSignature()
	authMsg := WSMessage{
		Op:   "auth",
		Args: []interface{}{ws.apiKey, expires, signature},
	}

	if err := conn.WriteJSON(authMsg); err != nil {
		return fmt.Errorf("failed to send auth message: %w", err)
	}

	go ws.readPrivateMessages()
	go ws.pingPrivate()

	time.Sleep(500 * time.Millisecond)
	ws.authenticated = true

	return nil
}

func (ws *WebSocket) connectPublic() error {
	ws.mu.Lock()
	defer ws.mu.Unlock()

	if ws.publicConn != nil {
		return nil
	}

	conn, _, err := websocket.DefaultDialer.Dial(ws.publicURL, nil)
	if err != nil {
		return fmt.Errorf("failed to connect to public websocket: %w", err)
	}

	ws.publicConn = conn

	go ws.readPublicMessages()
	go ws.pingPublic()

	return nil
}

func (ws *WebSocket) readPrivateMessages() {
	for {
		ws.mu.RLock()
		conn := ws.privateConn
		ws.mu.RUnlock()

		if conn == nil {
			return
		}

		var msg WSResponse
		if err := conn.ReadJSON(&msg); err != nil {
			log.Printf("Error reading private message: %v", err)
			return
		}

		ws.handlePrivateMessage(&msg)
	}
}

func (ws *WebSocket) readPublicMessages() {
	for {
		ws.mu.RLock()
		conn := ws.publicConn
		ws.mu.RUnlock()

		if conn == nil {
			return
		}

		var msg WSResponse
		if err := conn.ReadJSON(&msg); err != nil {
			log.Printf("Error reading public message: %v", err)
			return
		}

		ws.handlePublicMessage(&msg)
	}
}

func (ws *WebSocket) handlePrivateMessage(msg *WSResponse) {
	if msg.Op == "auth" {
		if msg.Success {
			log.Println("WebSocket authenticated successfully")
		} else {
			log.Printf("WebSocket authentication failed: %s", msg.RetMsg)
		}
		return
	}

	if msg.Topic == "" {
		return
	}

	switch {
	case msg.Topic == "order":
		if ws.onOrderUpdate != nil {
			var data []OrderUpdateData
			if err := json.Unmarshal(msg.Data, &data); err == nil {
				for _, order := range data {
					ws.onOrderUpdate(&order)
				}
			}
		}
	case msg.Topic == "position":
		if ws.onPositionUpdate != nil {
			var data []PositionUpdateData
			if err := json.Unmarshal(msg.Data, &data); err == nil {
				for _, position := range data {
					ws.onPositionUpdate(&position)
				}
			}
		}
	case msg.Topic == "execution":
		if ws.onExecutionUpdate != nil {
			var data []ExecutionUpdateData
			if err := json.Unmarshal(msg.Data, &data); err == nil {
				for _, execution := range data {
					ws.onExecutionUpdate(&execution)
				}
			}
		}
	case msg.Topic == "wallet":
		if ws.onWalletUpdate != nil {
			var data []WalletUpdateData
			if err := json.Unmarshal(msg.Data, &data); err == nil {
				for _, wallet := range data {
					ws.onWalletUpdate(&wallet)
				}
			}
		}
	}
}

func (ws *WebSocket) handlePublicMessage(msg *WSResponse) {
	if msg.Topic == "" {
		return
	}

	if ws.onOrderbookUpdate != nil {
		var data OrderbookData
		if err := json.Unmarshal(msg.Data, &data); err == nil {
			ws.onOrderbookUpdate(&data)
		}
	}
}

func (ws *WebSocket) pingPrivate() {
	ticker := time.NewTicker(20 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		ws.mu.RLock()
		conn := ws.privateConn
		ws.mu.RUnlock()

		if conn == nil {
			return
		}

		pingMsg := WSMessage{Op: "ping"}
		if err := conn.WriteJSON(pingMsg); err != nil {
			log.Printf("Failed to send ping: %v", err)
			return
		}
	}
}

func (ws *WebSocket) pingPublic() {
	ticker := time.NewTicker(20 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		ws.mu.RLock()
		conn := ws.publicConn
		ws.mu.RUnlock()

		if conn == nil {
			return
		}

		pingMsg := WSMessage{Op: "ping"}
		if err := conn.WriteJSON(pingMsg); err != nil {
			log.Printf("Failed to send ping: %v", err)
			return
		}
	}
}

func (ws *WebSocket) SubscribeOrder(callback func(*OrderUpdateData)) error {
	if err := ws.connectPrivate(); err != nil {
		return err
	}

	ws.onOrderUpdate = callback

	subMsg := WSMessage{
		Op:   "subscribe",
		Args: []interface{}{"order"},
	}

	ws.mu.RLock()
	conn := ws.privateConn
	ws.mu.RUnlock()

	return conn.WriteJSON(subMsg)
}

func (ws *WebSocket) SubscribePosition(callback func(*PositionUpdateData)) error {
	if err := ws.connectPrivate(); err != nil {
		return err
	}

	ws.onPositionUpdate = callback

	subMsg := WSMessage{
		Op:   "subscribe",
		Args: []interface{}{"position"},
	}

	ws.mu.RLock()
	conn := ws.privateConn
	ws.mu.RUnlock()

	return conn.WriteJSON(subMsg)
}

func (ws *WebSocket) SubscribeExecution(callback func(*ExecutionUpdateData)) error {
	if err := ws.connectPrivate(); err != nil {
		return err
	}

	ws.onExecutionUpdate = callback

	subMsg := WSMessage{
		Op:   "subscribe",
		Args: []interface{}{"execution"},
	}

	ws.mu.RLock()
	conn := ws.privateConn
	ws.mu.RUnlock()

	return conn.WriteJSON(subMsg)
}

func (ws *WebSocket) SubscribeWallet(callback func(*WalletUpdateData)) error {
	if err := ws.connectPrivate(); err != nil {
		return err
	}

	ws.onWalletUpdate = callback

	subMsg := WSMessage{
		Op:   "subscribe",
		Args: []interface{}{"wallet"},
	}

	ws.mu.RLock()
	conn := ws.privateConn
	ws.mu.RUnlock()

	return conn.WriteJSON(subMsg)
}

func (ws *WebSocket) SubscribeOrderbook(symbol string, callback func(*OrderbookData)) error {
	if err := ws.connectPublic(); err != nil {
		return err
	}

	ws.onOrderbookUpdate = callback

	topic := fmt.Sprintf("orderbook.50.%s", symbol)
	subMsg := WSMessage{
		Op:   "subscribe",
		Args: []interface{}{topic},
	}

	ws.mu.RLock()
	conn := ws.publicConn
	ws.mu.RUnlock()

	return conn.WriteJSON(subMsg)
}

func (ws *WebSocket) Close() error {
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
