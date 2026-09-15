package zoomex

import (
	"context"
	"encoding/json"
	"fmt"
)

// TradeService provides order and execution API operations.
type TradeService struct {
	client *Client
}

// PlaceOrderRequest specifies a new order and its optional execution controls.
type PlaceOrderRequest struct {
	Category              Category    `json:"category"`
	Symbol                string      `json:"symbol"`
	Side                  OrderSide   `json:"side"`
	OrderType             OrderType   `json:"orderType"`
	Qty                   string      `json:"qty"`
	Price                 string      `json:"price,omitempty"`
	MarketUnit            string      `json:"marketUnit,omitempty"`
	SlippageToleranceType string      `json:"slippageToleranceType,omitempty"`
	SlippageTolerance     string      `json:"slippageTolerance,omitempty"`
	TriggerDirection      int         `json:"triggerDirection,omitempty"`
	OrderFilter           string      `json:"orderFilter,omitempty"`
	TriggerPrice          string      `json:"triggerPrice,omitempty"`
	TriggerBy             string      `json:"triggerBy,omitempty"`
	TimeInForce           TimeInForce `json:"timeInForce,omitempty"`
	OrderLinkID           string      `json:"orderLinkId,omitempty"`
	ReduceOnly            bool        `json:"reduceOnly,omitempty"`
	CloseOnTrigger        bool        `json:"closeOnTrigger,omitempty"`
	TakeProfit            string      `json:"takeProfit,omitempty"`
	StopLoss              string      `json:"stopLoss,omitempty"`
	TpTriggerBy           string      `json:"tpTriggerBy,omitempty"`
	SlTriggerBy           string      `json:"slTriggerBy,omitempty"`
	SmpType               string      `json:"smpType,omitempty"`
	TpSlMode              TpSlMode    `json:"tpslMode,omitempty"`
	TpLimitPrice          string      `json:"tpLimitPrice,omitempty"`
	SlLimitPrice          string      `json:"slLimitPrice,omitempty"`
	TpOrderType           OrderType   `json:"tpOrderType,omitempty"`
	SlOrderType           OrderType   `json:"slOrderType,omitempty"`
	PositionIdx           int         `json:"positionIdx,omitempty"`
}

// PlaceOrderResponse contains identifiers assigned to a new order.
type PlaceOrderResponse struct {
	OrderID     string `json:"orderId"`
	OrderLinkID string `json:"orderLinkId"`
}

// AmendOrderRequest specifies changes to an existing order.
type AmendOrderRequest struct {
	Category    Category `json:"category"`
	Symbol      string   `json:"symbol"`
	OrderID     string   `json:"orderId,omitempty"`
	OrderLinkID string   `json:"orderLinkId,omitempty"`
	Qty         string   `json:"qty,omitempty"`
	Price       string   `json:"price,omitempty"`
	TakeProfit  string   `json:"takeProfit,omitempty"`
	StopLoss    string   `json:"stopLoss,omitempty"`
	TpTriggerBy string   `json:"tpTriggerBy,omitempty"`
	SlTriggerBy string   `json:"slTriggerBy,omitempty"`
}

// AmendOrderResponse contains identifiers for an amended order.
type AmendOrderResponse struct {
	OrderID     string `json:"orderId"`
	OrderLinkID string `json:"orderLinkId"`
}

// CancelOrderRequest identifies an order to cancel.
type CancelOrderRequest struct {
	Category    Category `json:"category"`
	Symbol      string   `json:"symbol"`
	OrderID     string   `json:"orderId,omitempty"`
	OrderLinkID string   `json:"orderLinkId,omitempty"`
	OrderFilter string   `json:"orderFilter,omitempty"`
}

// CancelOrderResponse contains identifiers for a cancellation request.
type CancelOrderResponse struct {
	OrderID     string `json:"orderId"`
	OrderLinkID string `json:"orderLinkId"`
}

// GetOpenOrdersRequest filters active and recently closed orders.
type GetOpenOrdersRequest struct {
	Category    Category `json:"category"`
	Symbol      string   `json:"symbol,omitempty"`
	BaseCoin    string   `json:"baseCoin,omitempty"`
	SettleCoin  string   `json:"settleCoin,omitempty"`
	OrderID     string   `json:"orderId,omitempty"`
	OrderLinkID string   `json:"orderLinkId,omitempty"`
	OrderFilter string   `json:"orderFilter,omitempty"`
	OpenOnly    int      `json:"openOnly,omitempty"`
	Limit       int      `json:"limit,omitempty"`
	Cursor      string   `json:"cursor,omitempty"`
}

// OpenOrdersResponse contains orders and a pagination cursor.
type OpenOrdersResponse struct {
	Category       Category `json:"category"`
	List           []Order  `json:"list"`
	NextPageCursor string   `json:"nextPageCursor"`
}

// Order describes an order returned by the Zoomex API.
type Order struct {
	OrderID            string      `json:"orderId"`
	OrderLinkID        string      `json:"orderLinkId"`
	Symbol             string      `json:"symbol"`
	Price              string      `json:"price"`
	Qty                string      `json:"qty"`
	Side               OrderSide   `json:"side"`
	PositionIdx        int         `json:"positionIdx"`
	OrderStatus        OrderStatus `json:"orderStatus"`
	CancelType         string      `json:"cancelType"`
	RejectReason       string      `json:"rejectReason"`
	AvgPrice           string      `json:"avgPrice"`
	LeavesQty          string      `json:"leavesQty"`
	LeavesValue        string      `json:"leavesValue"`
	CumExecQty         string      `json:"cumExecQty"`
	CumExecValue       string      `json:"cumExecValue"`
	CumExecFee         string      `json:"cumExecFee"`
	TimeInForce        TimeInForce `json:"timeInForce"`
	OrderType          OrderType   `json:"orderType"`
	StopOrderType      string      `json:"stopOrderType"`
	OrderIv            string      `json:"orderIv"`
	TriggerPrice       string      `json:"triggerPrice"`
	TakeProfit         string      `json:"takeProfit"`
	StopLoss           string      `json:"stopLoss"`
	TpTriggerBy        string      `json:"tpTriggerBy"`
	SlTriggerBy        string      `json:"slTriggerBy"`
	TriggerDirection   int         `json:"triggerDirection"`
	TriggerBy          string      `json:"triggerBy"`
	LastPriceOnCreated string      `json:"lastPriceOnCreated"`
	ReduceOnly         bool        `json:"reduceOnly"`
	CloseOnTrigger     bool        `json:"closeOnTrigger"`
	PlaceType          string      `json:"placeType"`
	SmpType            string      `json:"smpType"`
	SmpGroup           int         `json:"smpGroup"`
	SmpOrderID         string      `json:"smpOrderId"`
	CreatedTime        string      `json:"createdTime"`
	UpdatedTime        string      `json:"updatedTime"`
}

// CancelAllOrdersRequest selects orders to cancel in bulk.
type CancelAllOrdersRequest struct {
	Category      Category `json:"category"`
	Symbol        string   `json:"symbol,omitempty"`
	BaseCoin      string   `json:"baseCoin,omitempty"`
	SettleCoin    string   `json:"settleCoin,omitempty"`
	OrderFilter   string   `json:"orderFilter,omitempty"`
	StopOrderType string   `json:"stopOrderType,omitempty"`
}

// CancelAllOrdersResponse contains the bulk cancellation results.
type CancelAllOrdersResponse struct {
	List []struct {
		OrderID     string `json:"orderId"`
		OrderLinkID string `json:"orderLinkId"`
	} `json:"list"`
}

// GetOrderHistoryRequest filters historical orders.
type GetOrderHistoryRequest struct {
	Category    Category    `json:"category"`
	Symbol      string      `json:"symbol,omitempty"`
	BaseCoin    string      `json:"baseCoin,omitempty"`
	OrderID     string      `json:"orderId,omitempty"`
	OrderLinkID string      `json:"orderLinkId,omitempty"`
	OrderFilter string      `json:"orderFilter,omitempty"`
	OrderStatus OrderStatus `json:"orderStatus,omitempty"`
	StartTime   int64       `json:"startTime,omitempty"`
	EndTime     int64       `json:"endTime,omitempty"`
	Limit       int         `json:"limit,omitempty"`
	Cursor      string      `json:"cursor,omitempty"`
}

// OrderHistoryResponse contains historical orders and a pagination cursor.
type OrderHistoryResponse struct {
	Category       Category `json:"category"`
	List           []Order  `json:"list"`
	NextPageCursor string   `json:"nextPageCursor"`
}

// GetTradeHistoryRequest filters historical executions.
type GetTradeHistoryRequest struct {
	Category    Category `json:"category"`
	Symbol      string   `json:"symbol,omitempty"`
	OrderID     string   `json:"orderId,omitempty"`
	OrderLinkID string   `json:"orderLinkId,omitempty"`
	BaseCoin    string   `json:"baseCoin,omitempty"`
	StartTime   int64    `json:"startTime,omitempty"`
	EndTime     int64    `json:"endTime,omitempty"`
	ExecType    string   `json:"execType,omitempty"`
	Limit       int      `json:"limit,omitempty"`
	Cursor      string   `json:"cursor,omitempty"`
}

// TradeHistoryResponse contains executions and a pagination cursor.
type TradeHistoryResponse struct {
	Category       Category    `json:"category"`
	List           []Execution `json:"list"`
	NextPageCursor string      `json:"nextPageCursor"`
}

// Execution describes a completed order execution.
type Execution struct {
	Symbol          string    `json:"symbol"`
	OrderID         string    `json:"orderId"`
	OrderLinkID     string    `json:"orderLinkId"`
	Side            OrderSide `json:"side"`
	OrderPrice      string    `json:"orderPrice"`
	OrderQty        string    `json:"orderQty"`
	LeavesQty       string    `json:"leavesQty"`
	OrderType       OrderType `json:"orderType"`
	StopOrderType   string    `json:"stopOrderType"`
	ExecFee         string    `json:"execFee"`
	ExecID          string    `json:"execId"`
	ExecPrice       string    `json:"execPrice"`
	ExecQty         string    `json:"execQty"`
	ExecType        string    `json:"execType"`
	ExecValue       string    `json:"execValue"`
	ExecTime        string    `json:"execTime"`
	IsMaker         bool      `json:"isMaker"`
	FeeRate         string    `json:"feeRate"`
	TradeIv         string    `json:"tradeIv"`
	MarkIv          string    `json:"markIv"`
	MarkPrice       string    `json:"markPrice"`
	IndexPrice      string    `json:"indexPrice"`
	UnderlyingPrice string    `json:"underlyingPrice"`
	BlockTradeID    string    `json:"blockTradeId"`
	ClosedSize      string    `json:"closedSize"`
}

// PlaceOrder creates a new order.
func (s *TradeService) PlaceOrder(ctx context.Context, req *PlaceOrderRequest) (*PlaceOrderResponse, error) {
	params := map[string]interface{}{
		"category":  req.Category,
		"symbol":    req.Symbol,
		"side":      req.Side,
		"orderType": req.OrderType,
		"qty":       req.Qty,
	}

	if req.Price != "" {
		params["price"] = req.Price
	}
	if req.MarketUnit != "" {
		params["marketUnit"] = req.MarketUnit
	}
	if req.SlippageToleranceType != "" {
		params["slippageToleranceType"] = req.SlippageToleranceType
	}
	if req.SlippageTolerance != "" {
		params["slippageTolerance"] = req.SlippageTolerance
	}
	if req.TriggerDirection != 0 {
		params["triggerDirection"] = req.TriggerDirection
	}
	if req.OrderFilter != "" {
		params["orderFilter"] = req.OrderFilter
	}
	if req.TriggerPrice != "" {
		params["triggerPrice"] = req.TriggerPrice
	}
	if req.TriggerBy != "" {
		params["triggerBy"] = req.TriggerBy
	}
	if req.TimeInForce != "" {
		params["timeInForce"] = req.TimeInForce
	}
	if req.OrderLinkID != "" {
		params["orderLinkId"] = req.OrderLinkID
	}
	if req.ReduceOnly {
		params["reduceOnly"] = req.ReduceOnly
	}
	if req.CloseOnTrigger {
		params["closeOnTrigger"] = req.CloseOnTrigger
	}
	if req.SmpType != "" {
		params["smpType"] = req.SmpType
	}
	if req.TpSlMode != "" {
		params["tpslMode"] = req.TpSlMode
	}
	if req.TpLimitPrice != "" {
		params["tpLimitPrice"] = req.TpLimitPrice
	}
	if req.SlLimitPrice != "" {
		params["slLimitPrice"] = req.SlLimitPrice
	}
	if req.TpOrderType != "" {
		params["tpOrderType"] = req.TpOrderType
	}
	if req.SlOrderType != "" {
		params["slOrderType"] = req.SlOrderType
	}
	if req.TakeProfit != "" {
		params["takeProfit"] = req.TakeProfit
	}
	if req.StopLoss != "" {
		params["stopLoss"] = req.StopLoss
	}
	if req.TpTriggerBy != "" {
		params["tpTriggerBy"] = req.TpTriggerBy
	}
	if req.SlTriggerBy != "" {
		params["slTriggerBy"] = req.SlTriggerBy
	}
	if req.PositionIdx != 0 {
		params["positionIdx"] = req.PositionIdx
	}

	resp, err := s.client.doRequest(ctx, "POST", "/cloud/trade/v3/order/create", params, true)
	if err != nil {
		return nil, err
	}

	var result PlaceOrderResponse
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal place order response: %w", err)
	}

	return &result, nil
}

// AmendOrder changes an existing order.
func (s *TradeService) AmendOrder(ctx context.Context, req *AmendOrderRequest) (*AmendOrderResponse, error) {
	params := map[string]interface{}{
		"category": req.Category,
		"symbol":   req.Symbol,
	}

	if req.OrderID != "" {
		params["orderId"] = req.OrderID
	}
	if req.OrderLinkID != "" {
		params["orderLinkId"] = req.OrderLinkID
	}
	if req.Qty != "" {
		params["qty"] = req.Qty
	}
	if req.Price != "" {
		params["price"] = req.Price
	}
	if req.TakeProfit != "" {
		params["takeProfit"] = req.TakeProfit
	}
	if req.StopLoss != "" {
		params["stopLoss"] = req.StopLoss
	}
	if req.TpTriggerBy != "" {
		params["tpTriggerBy"] = req.TpTriggerBy
	}
	if req.SlTriggerBy != "" {
		params["slTriggerBy"] = req.SlTriggerBy
	}

	resp, err := s.client.doRequest(ctx, "POST", "/cloud/trade/v3/order/amend", params, true)
	if err != nil {
		return nil, err
	}

	var result AmendOrderResponse
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal amend order response: %w", err)
	}

	return &result, nil
}

// CancelOrder cancels an order identified by req.
func (s *TradeService) CancelOrder(ctx context.Context, req *CancelOrderRequest) (*CancelOrderResponse, error) {
	params := map[string]interface{}{
		"category": req.Category,
		"symbol":   req.Symbol,
	}

	if req.OrderID != "" {
		params["orderId"] = req.OrderID
	}
	if req.OrderLinkID != "" {
		params["orderLinkId"] = req.OrderLinkID
	}
	if req.OrderFilter != "" {
		params["orderFilter"] = req.OrderFilter
	}

	resp, err := s.client.doRequest(ctx, "POST", "/cloud/trade/v3/order/cancel", params, true)
	if err != nil {
		return nil, err
	}

	var result CancelOrderResponse
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal cancel order response: %w", err)
	}

	return &result, nil
}

// GetOpenOrders returns active or recently closed orders matching req.
func (s *TradeService) GetOpenOrders(ctx context.Context, req *GetOpenOrdersRequest) (*OpenOrdersResponse, error) {
	params := map[string]interface{}{
		"category": req.Category,
	}

	if req.Symbol != "" {
		params["symbol"] = req.Symbol
	}
	if req.BaseCoin != "" {
		params["baseCoin"] = req.BaseCoin
	}
	if req.SettleCoin != "" {
		params["settleCoin"] = req.SettleCoin
	}
	if req.OrderID != "" {
		params["orderId"] = req.OrderID
	}
	if req.OrderLinkID != "" {
		params["orderLinkId"] = req.OrderLinkID
	}
	if req.OrderFilter != "" {
		params["orderFilter"] = req.OrderFilter
	}
	if req.OpenOnly != 0 {
		params["openOnly"] = req.OpenOnly
	}
	if req.Limit > 0 {
		params["limit"] = req.Limit
	}
	if req.Cursor != "" {
		params["cursor"] = req.Cursor
	}

	resp, err := s.client.doRequest(ctx, "GET", "/cloud/trade/v3/order/realtime", params, true)
	if err != nil {
		return nil, err
	}

	var result OpenOrdersResponse
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal open orders response: %w", err)
	}

	return &result, nil
}

// CancelAllOrders cancels every order selected by req.
func (s *TradeService) CancelAllOrders(ctx context.Context, req *CancelAllOrdersRequest) (*CancelAllOrdersResponse, error) {
	params := map[string]interface{}{
		"category": req.Category,
	}

	if req.Symbol != "" {
		params["symbol"] = req.Symbol
	}
	if req.BaseCoin != "" {
		params["baseCoin"] = req.BaseCoin
	}
	if req.SettleCoin != "" {
		params["settleCoin"] = req.SettleCoin
	}
	if req.OrderFilter != "" {
		params["orderFilter"] = req.OrderFilter
	}
	if req.StopOrderType != "" {
		params["stopOrderType"] = req.StopOrderType
	}

	resp, err := s.client.doRequest(ctx, "POST", "/cloud/trade/v3/order/cancel-all", params, true)
	if err != nil {
		return nil, err
	}

	var result CancelAllOrdersResponse
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal cancel all orders response: %w", err)
	}

	return &result, nil
}

// GetOrderHistory returns historical orders matching req.
func (s *TradeService) GetOrderHistory(ctx context.Context, req *GetOrderHistoryRequest) (*OrderHistoryResponse, error) {
	params := map[string]interface{}{
		"category": req.Category,
	}

	if req.Symbol != "" {
		params["symbol"] = req.Symbol
	}
	if req.BaseCoin != "" {
		params["baseCoin"] = req.BaseCoin
	}
	if req.OrderID != "" {
		params["orderId"] = req.OrderID
	}
	if req.OrderLinkID != "" {
		params["orderLinkId"] = req.OrderLinkID
	}
	if req.OrderFilter != "" {
		params["orderFilter"] = req.OrderFilter
	}
	if req.OrderStatus != "" {
		params["orderStatus"] = req.OrderStatus
	}
	if req.StartTime > 0 {
		params["startTime"] = req.StartTime
	}
	if req.EndTime > 0 {
		params["endTime"] = req.EndTime
	}
	if req.Limit > 0 {
		params["limit"] = req.Limit
	}
	if req.Cursor != "" {
		params["cursor"] = req.Cursor
	}

	resp, err := s.client.doRequest(ctx, "GET", "/cloud/trade/v3/order/history", params, true)
	if err != nil {
		return nil, err
	}

	var result OrderHistoryResponse
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal order history response: %w", err)
	}

	return &result, nil
}

// GetTradeHistory returns historical executions matching req.
func (s *TradeService) GetTradeHistory(ctx context.Context, req *GetTradeHistoryRequest) (*TradeHistoryResponse, error) {
	params := map[string]interface{}{
		"category": req.Category,
	}

	if req.Symbol != "" {
		params["symbol"] = req.Symbol
	}
	if req.OrderID != "" {
		params["orderId"] = req.OrderID
	}
	if req.OrderLinkID != "" {
		params["orderLinkId"] = req.OrderLinkID
	}
	if req.BaseCoin != "" {
		params["baseCoin"] = req.BaseCoin
	}
	if req.StartTime > 0 {
		params["startTime"] = req.StartTime
	}
	if req.EndTime > 0 {
		params["endTime"] = req.EndTime
	}
	if req.ExecType != "" {
		params["execType"] = req.ExecType
	}
	if req.Limit > 0 {
		params["limit"] = req.Limit
	}
	if req.Cursor != "" {
		params["cursor"] = req.Cursor
	}

	resp, err := s.client.doRequest(ctx, "GET", "/cloud/trade/v3/execution/list", params, true)
	if err != nil {
		return nil, err
	}

	var result TradeHistoryResponse
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal trade history response: %w", err)
	}

	return &result, nil
}
