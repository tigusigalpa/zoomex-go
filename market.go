package zoomex

import (
	"context"
	"encoding/json"
	"fmt"
)

// MarketService provides public market-data API operations.
type MarketService struct {
	client *Client
}

// ServerTimeResponse contains the server time in seconds and nanoseconds.
type ServerTimeResponse struct {
	TimeSecond string `json:"timeSecond"`
	TimeNano   string `json:"timeNano"`
}

// GetKlineRequest specifies a candlestick series to query.
type GetKlineRequest struct {
	Category Category `json:"category"`
	Symbol   string   `json:"symbol"`
	Interval Interval `json:"interval"`
	Start    int64    `json:"start,omitempty"`
	End      int64    `json:"end,omitempty"`
	Limit    int      `json:"limit,omitempty"`
}

// KlineResponse contains candlesticks for one market.
type KlineResponse struct {
	Category Category   `json:"category"`
	Symbol   string     `json:"symbol"`
	List     [][]string `json:"list"`
}

// GetInstrumentsInfoRequest filters instrument metadata.
type GetInstrumentsInfoRequest struct {
	Category Category `json:"category"`
	Symbol   string   `json:"symbol,omitempty"`
	Status   string   `json:"status,omitempty"`
	BaseCoin string   `json:"baseCoin,omitempty"`
	Limit    int      `json:"limit,omitempty"`
	Cursor   string   `json:"cursor,omitempty"`
}

// InstrumentsInfoResponse contains instrument metadata and a pagination cursor.
type InstrumentsInfoResponse struct {
	Category       Category     `json:"category"`
	List           []Instrument `json:"list"`
	NextPageCursor string       `json:"nextPageCursor"`
}

// Instrument describes a tradable Zoomex market.
type Instrument struct {
	Symbol          string `json:"symbol"`
	ContractType    string `json:"contractType"`
	Status          string `json:"status"`
	BaseCoin        string `json:"baseCoin"`
	QuoteCoin       string `json:"quoteCoin"`
	LaunchTime      string `json:"launchTime"`
	DeliveryTime    string `json:"deliveryTime"`
	DeliveryFeeRate string `json:"deliveryFeeRate"`
	PriceScale      string `json:"priceScale"`
	LeverageFilter  struct {
		MinLeverage  string `json:"minLeverage"`
		MaxLeverage  string `json:"maxLeverage"`
		LeverageStep string `json:"leverageStep"`
	} `json:"leverageFilter"`
	PriceFilter struct {
		MinPrice string `json:"minPrice"`
		MaxPrice string `json:"maxPrice"`
		TickSize string `json:"tickSize"`
	} `json:"priceFilter"`
	LotSizeFilter struct {
		MaxOrderQty         string `json:"maxOrderQty"`
		MinOrderQty         string `json:"minOrderQty"`
		QtyStep             string `json:"qtyStep"`
		PostOnlyMaxOrderQty string `json:"postOnlyMaxOrderQty"`
	} `json:"lotSizeFilter"`
	UnifiedMarginTrade bool   `json:"unifiedMarginTrade"`
	FundingInterval    int    `json:"fundingInterval"`
	SettleCoin         string `json:"settleCoin"`
}

// GetOrderbookRequest specifies an orderbook snapshot to query.
type GetOrderbookRequest struct {
	Category Category `json:"category"`
	Symbol   string   `json:"symbol"`
	Limit    int      `json:"limit,omitempty"`
}

// OrderbookResponse contains an orderbook snapshot.
type OrderbookResponse struct {
	Symbol    string     `json:"s"`
	Bids      [][]string `json:"b"`
	Asks      [][]string `json:"a"`
	Timestamp int64      `json:"ts"`
	UpdateID  int64      `json:"u"`
}

// GetTickersRequest filters ticker data by category and optional symbol.
type GetTickersRequest struct {
	Category Category `json:"category"`
	Symbol   string   `json:"symbol,omitempty"`
	BaseCoin string   `json:"baseCoin,omitempty"`
	ExpDate  string   `json:"expDate,omitempty"`
}

// TickersResponse contains ticker data for a market category.
type TickersResponse struct {
	Category Category `json:"category"`
	List     []Ticker `json:"list"`
}

// Ticker contains 24-hour statistics and pricing for one market.
type Ticker struct {
	Symbol                 string `json:"symbol"`
	LastPrice              string `json:"lastPrice"`
	IndexPrice             string `json:"indexPrice"`
	MarkPrice              string `json:"markPrice"`
	PrevPrice24h           string `json:"prevPrice24h"`
	Price24hPcnt           string `json:"price24hPcnt"`
	HighPrice24h           string `json:"highPrice24h"`
	LowPrice24h            string `json:"lowPrice24h"`
	PrevPrice1h            string `json:"prevPrice1h"`
	OpenInterest           string `json:"openInterest"`
	OpenInterestValue      string `json:"openInterestValue"`
	Turnover24h            string `json:"turnover24h"`
	Volume24h              string `json:"volume24h"`
	FundingRate            string `json:"fundingRate"`
	NextFundingTime        string `json:"nextFundingTime"`
	PredictedDeliveryPrice string `json:"predictedDeliveryPrice"`
	BasisRate              string `json:"basisRate"`
	DeliveryFeeRate        string `json:"deliveryFeeRate"`
	DeliveryTime           string `json:"deliveryTime"`
	Ask1Size               string `json:"ask1Size"`
	Bid1Price              string `json:"bid1Price"`
	Ask1Price              string `json:"ask1Price"`
	Bid1Size               string `json:"bid1Size"`
}

// GetFundingRateHistoryRequest filters funding-rate history.
type GetFundingRateHistoryRequest struct {
	Category  Category `json:"category"`
	Symbol    string   `json:"symbol"`
	StartTime int64    `json:"startTime,omitempty"`
	EndTime   int64    `json:"endTime,omitempty"`
	Limit     int      `json:"limit,omitempty"`
}

// FundingRateHistoryResponse contains historical funding rates.
type FundingRateHistoryResponse struct {
	Category Category           `json:"category"`
	List     []FundingRateEntry `json:"list"`
}

// FundingRateEntry describes a historical funding rate.
type FundingRateEntry struct {
	Symbol               string `json:"symbol"`
	FundingRate          string `json:"fundingRate"`
	FundingRateTimestamp string `json:"fundingRateTimestamp"`
}

// GetPublicTradingHistoryRequest filters recent public trades.
type GetPublicTradingHistoryRequest struct {
	Category Category `json:"category"`
	Symbol   string   `json:"symbol"`
	BaseCoin string   `json:"baseCoin,omitempty"`
	Limit    int      `json:"limit,omitempty"`
}

// PublicTradingHistoryResponse contains recent public trades.
type PublicTradingHistoryResponse struct {
	Category Category      `json:"category"`
	List     []PublicTrade `json:"list"`
}

// PublicTrade describes a public market execution.
type PublicTrade struct {
	ExecID       string    `json:"execId"`
	Symbol       string    `json:"symbol"`
	Price        string    `json:"price"`
	Size         string    `json:"size"`
	Side         OrderSide `json:"side"`
	Time         string    `json:"time"`
	IsBlockTrade bool      `json:"isBlockTrade"`
}

// GetRiskLimitRequest filters market risk-limit tiers.
type GetRiskLimitRequest struct {
	Category Category `json:"category"`
	Symbol   string   `json:"symbol,omitempty"`
}

// RiskLimitResponse contains risk-limit tiers for a market category.
type RiskLimitResponse struct {
	Category Category    `json:"category"`
	List     []RiskLimit `json:"list"`
}

// RiskLimit describes one risk-limit tier.
type RiskLimit struct {
	ID                int    `json:"id"`
	Symbol            string `json:"symbol"`
	RiskLimitValue    string `json:"riskLimitValue"`
	MaintenanceMargin string `json:"maintenanceMargin"`
	InitialMargin     string `json:"initialMargin"`
	IsLowestRisk      int    `json:"isLowestRisk"`
	MaxLeverage       string `json:"maxLeverage"`
}

// GetServerTime returns the current Zoomex server time.
func (s *MarketService) GetServerTime(ctx context.Context) (*ServerTimeResponse, error) {
	resp, err := s.client.doRequest(ctx, "GET", "/cloud/trade/v3/market/time", nil, false)
	if err != nil {
		return nil, err
	}

	var result ServerTimeResponse
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal server time response: %w", err)
	}

	return &result, nil
}

// GetKline returns candlesticks matching req.
func (s *MarketService) GetKline(ctx context.Context, req *GetKlineRequest) (*KlineResponse, error) {
	params := map[string]interface{}{
		"category": req.Category,
		"symbol":   req.Symbol,
		"interval": req.Interval,
	}
	if req.Start > 0 {
		params["start"] = req.Start
	}
	if req.End > 0 {
		params["end"] = req.End
	}
	if req.Limit > 0 {
		params["limit"] = req.Limit
	}

	resp, err := s.client.doRequest(ctx, "GET", "/cloud/trade/v3/market/kline", params, false)
	if err != nil {
		return nil, err
	}

	var result KlineResponse
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal kline response: %w", err)
	}

	return &result, nil
}

// GetMarkPriceKline returns mark-price candlesticks matching req.
func (s *MarketService) GetMarkPriceKline(ctx context.Context, req *GetKlineRequest) (*KlineResponse, error) {
	params := map[string]interface{}{
		"category": req.Category,
		"symbol":   req.Symbol,
		"interval": req.Interval,
	}
	if req.Start > 0 {
		params["start"] = req.Start
	}
	if req.End > 0 {
		params["end"] = req.End
	}
	if req.Limit > 0 {
		params["limit"] = req.Limit
	}

	resp, err := s.client.doRequest(ctx, "GET", "/cloud/trade/v3/market/mark-price-kline", params, false)
	if err != nil {
		return nil, err
	}

	var result KlineResponse
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal mark price kline response: %w", err)
	}

	return &result, nil
}

// GetIndexPriceKline returns index-price candlesticks matching req.
func (s *MarketService) GetIndexPriceKline(ctx context.Context, req *GetKlineRequest) (*KlineResponse, error) {
	params := map[string]interface{}{
		"category": req.Category,
		"symbol":   req.Symbol,
		"interval": req.Interval,
	}
	if req.Start > 0 {
		params["start"] = req.Start
	}
	if req.End > 0 {
		params["end"] = req.End
	}
	if req.Limit > 0 {
		params["limit"] = req.Limit
	}

	resp, err := s.client.doRequest(ctx, "GET", "/cloud/trade/v3/market/index-price-kline", params, false)
	if err != nil {
		return nil, err
	}

	var result KlineResponse
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal index price kline response: %w", err)
	}

	return &result, nil
}

// GetPremiumIndexPriceKline returns premium-index candlesticks matching req.
func (s *MarketService) GetPremiumIndexPriceKline(ctx context.Context, req *GetKlineRequest) (*KlineResponse, error) {
	params := map[string]interface{}{
		"category": req.Category,
		"symbol":   req.Symbol,
		"interval": req.Interval,
	}
	if req.Start > 0 {
		params["start"] = req.Start
	}
	if req.End > 0 {
		params["end"] = req.End
	}
	if req.Limit > 0 {
		params["limit"] = req.Limit
	}

	resp, err := s.client.doRequest(ctx, "GET", "/cloud/trade/v3/market/premium-index-price-kline", params, false)
	if err != nil {
		return nil, err
	}

	var result KlineResponse
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal premium index price kline response: %w", err)
	}

	return &result, nil
}

// GetInstrumentsInfo returns instrument metadata matching req.
func (s *MarketService) GetInstrumentsInfo(ctx context.Context, req *GetInstrumentsInfoRequest) (*InstrumentsInfoResponse, error) {
	params := map[string]interface{}{
		"category": req.Category,
	}
	if req.Symbol != "" {
		params["symbol"] = req.Symbol
	}
	if req.Status != "" {
		params["status"] = req.Status
	}
	if req.BaseCoin != "" {
		params["baseCoin"] = req.BaseCoin
	}
	if req.Limit > 0 {
		params["limit"] = req.Limit
	}
	if req.Cursor != "" {
		params["cursor"] = req.Cursor
	}

	resp, err := s.client.doRequest(ctx, "GET", "/cloud/trade/v3/market/instruments-info", params, false)
	if err != nil {
		return nil, err
	}

	var result InstrumentsInfoResponse
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal instruments info response: %w", err)
	}

	return &result, nil
}

// GetOrderbook returns an orderbook snapshot matching req.
func (s *MarketService) GetOrderbook(ctx context.Context, req *GetOrderbookRequest) (*OrderbookResponse, error) {
	params := map[string]interface{}{
		"category": req.Category,
		"symbol":   req.Symbol,
	}
	if req.Limit > 0 {
		params["limit"] = req.Limit
	}

	resp, err := s.client.doRequest(ctx, "GET", "/cloud/trade/v3/market/orderbook", params, false)
	if err != nil {
		return nil, err
	}

	var result OrderbookResponse
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal orderbook response: %w", err)
	}

	return &result, nil
}

// GetTickers returns ticker data matching req.
func (s *MarketService) GetTickers(ctx context.Context, req *GetTickersRequest) (*TickersResponse, error) {
	params := map[string]interface{}{
		"category": req.Category,
	}
	if req.Symbol != "" {
		params["symbol"] = req.Symbol
	}
	resp, err := s.client.doRequest(ctx, "GET", "/cloud/trade/v3/market/tickers", params, false)
	if err != nil {
		return nil, err
	}

	var result TickersResponse
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal tickers response: %w", err)
	}

	return &result, nil
}

// GetFundingRateHistory returns funding-rate history matching req.
func (s *MarketService) GetFundingRateHistory(ctx context.Context, req *GetFundingRateHistoryRequest) (*FundingRateHistoryResponse, error) {
	params := map[string]interface{}{
		"category": req.Category,
		"symbol":   req.Symbol,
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

	resp, err := s.client.doRequest(ctx, "GET", "/cloud/trade/v3/market/funding/history", params, false)
	if err != nil {
		return nil, err
	}

	var result FundingRateHistoryResponse
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal funding rate history response: %w", err)
	}

	return &result, nil
}

// GetPublicTradingHistory returns recent public trades matching req.
func (s *MarketService) GetPublicTradingHistory(ctx context.Context, req *GetPublicTradingHistoryRequest) (*PublicTradingHistoryResponse, error) {
	params := map[string]interface{}{
		"category": req.Category,
		"symbol":   req.Symbol,
	}
	if req.Limit > 0 {
		params["limit"] = req.Limit
	}

	resp, err := s.client.doRequest(ctx, "GET", "/cloud/trade/v3/market/recent-trade", params, false)
	if err != nil {
		return nil, err
	}

	var result PublicTradingHistoryResponse
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal public trading history response: %w", err)
	}

	return &result, nil
}

// GetRiskLimit returns market risk-limit tiers matching req.
func (s *MarketService) GetRiskLimit(ctx context.Context, req *GetRiskLimitRequest) (*RiskLimitResponse, error) {
	params := map[string]interface{}{
		"category": req.Category,
	}
	if req.Symbol != "" {
		params["symbol"] = req.Symbol
	}

	resp, err := s.client.doRequest(ctx, "GET", "/cloud/trade/v3/market/risk-limit", params, false)
	if err != nil {
		return nil, err
	}

	var result RiskLimitResponse
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal risk limit response: %w", err)
	}

	return &result, nil
}
