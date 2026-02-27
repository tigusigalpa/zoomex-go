package zoomex

import (
	"context"
	"encoding/json"
	"fmt"
)

type PositionService struct {
	client *Client
}

type GetPositionInfoRequest struct {
	Category    Category `json:"category"`
	Symbol      string   `json:"symbol,omitempty"`
	BaseCoin    string   `json:"baseCoin,omitempty"`
	SettleCoin  string   `json:"settleCoin,omitempty"`
	Limit       int      `json:"limit,omitempty"`
	Cursor      string   `json:"cursor,omitempty"`
}

type PositionInfoResponse struct {
	Category       Category   `json:"category"`
	List           []Position `json:"list"`
	NextPageCursor string     `json:"nextPageCursor"`
}

type Position struct {
	PositionIdx            int        `json:"positionIdx"`
	RiskID                 int        `json:"riskId"`
	RiskLimitValue         string     `json:"riskLimitValue"`
	Symbol                 string     `json:"symbol"`
	Side                   string     `json:"side"`
	Size                   string     `json:"size"`
	AvgPrice               string     `json:"avgPrice"`
	PositionValue          string     `json:"positionValue"`
	TradeMode              int        `json:"tradeMode"`
	PositionStatus         string     `json:"positionStatus"`
	AutoAddMargin          int        `json:"autoAddMargin"`
	AdlRankIndicator       int        `json:"adlRankIndicator"`
	Leverage               string     `json:"leverage"`
	PositionBalance        string     `json:"positionBalance"`
	MarkPrice              string     `json:"markPrice"`
	LiqPrice               string     `json:"liqPrice"`
	BustPrice              string     `json:"bustPrice"`
	PositionMM             string     `json:"positionMM"`
	PositionIM             string     `json:"positionIM"`
	TpSlMode               TpSlMode   `json:"tpslMode"`
	TakeProfit             string     `json:"takeProfit"`
	StopLoss               string     `json:"stopLoss"`
	TrailingStop           string     `json:"trailingStop"`
	UnrealisedPnl          string     `json:"unrealisedPnl"`
	CumRealisedPnl         string     `json:"cumRealisedPnl"`
	CreatedTime            string     `json:"createdTime"`
	UpdatedTime            string     `json:"updatedTime"`
}

type SetLeverageRequest struct {
	Category     Category `json:"category"`
	Symbol       string   `json:"symbol"`
	BuyLeverage  string   `json:"buyLeverage"`
	SellLeverage string   `json:"sellLeverage"`
}

type SetLeverageResponse struct {
	Category     Category `json:"category"`
	Symbol       string   `json:"symbol"`
	BuyLeverage  string   `json:"buyLeverage"`
	SellLeverage string   `json:"sellLeverage"`
}

type SwitchIsolatedRequest struct {
	Category   Category   `json:"category"`
	Symbol     string     `json:"symbol"`
	TradeMode  MarginMode `json:"tradeMode"`
	BuyLeverage  string   `json:"buyLeverage"`
	SellLeverage string   `json:"sellLeverage"`
}

type SwitchIsolatedResponse struct {
	Category     Category `json:"category"`
	Symbol       string   `json:"symbol"`
}

type SetTradingStopRequest struct {
	Category        Category `json:"category"`
	Symbol          string   `json:"symbol"`
	TakeProfit      string   `json:"takeProfit,omitempty"`
	StopLoss        string   `json:"stopLoss,omitempty"`
	TrailingStop    string   `json:"trailingStop,omitempty"`
	TpTriggerBy     string   `json:"tpTriggerBy,omitempty"`
	SlTriggerBy     string   `json:"slTriggerBy,omitempty"`
	ActivePrice     string   `json:"activePrice,omitempty"`
	TpSlMode        TpSlMode `json:"tpslMode,omitempty"`
	TpSize          string   `json:"tpSize,omitempty"`
	SlSize          string   `json:"slSize,omitempty"`
	TpLimitPrice    string   `json:"tpLimitPrice,omitempty"`
	SlLimitPrice    string   `json:"slLimitPrice,omitempty"`
	TpOrderType     string   `json:"tpOrderType,omitempty"`
	SlOrderType     string   `json:"slOrderType,omitempty"`
	PositionIdx     int      `json:"positionIdx,omitempty"`
}

type SetTradingStopResponse struct {
	Category    Category `json:"category"`
	Symbol      string   `json:"symbol"`
}

type SetRiskLimitRequest struct {
	Category   Category `json:"category"`
	Symbol     string   `json:"symbol"`
	RiskID     int      `json:"riskId"`
	PositionIdx int     `json:"positionIdx,omitempty"`
}

type SetRiskLimitResponse struct {
	Category   Category `json:"category"`
	RiskID     int      `json:"riskId"`
}

func (s *PositionService) GetPositionInfo(ctx context.Context, req *GetPositionInfoRequest) (*PositionInfoResponse, error) {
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
	if req.Limit > 0 {
		params["limit"] = req.Limit
	}
	if req.Cursor != "" {
		params["cursor"] = req.Cursor
	}

	resp, err := s.client.doRequest(ctx, "GET", "/v3/private/position/list", params, true)
	if err != nil {
		return nil, err
	}

	var result PositionInfoResponse
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal position info response: %w", err)
	}

	return &result, nil
}

func (s *PositionService) SetLeverage(ctx context.Context, req *SetLeverageRequest) (*SetLeverageResponse, error) {
	params := map[string]interface{}{
		"category":     req.Category,
		"symbol":       req.Symbol,
		"buyLeverage":  req.BuyLeverage,
		"sellLeverage": req.SellLeverage,
	}

	resp, err := s.client.doRequest(ctx, "POST", "/v3/private/position/set-leverage", params, true)
	if err != nil {
		return nil, err
	}

	var result SetLeverageResponse
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal set leverage response: %w", err)
	}

	return &result, nil
}

func (s *PositionService) SwitchIsolated(ctx context.Context, req *SwitchIsolatedRequest) (*SwitchIsolatedResponse, error) {
	params := map[string]interface{}{
		"category":     req.Category,
		"symbol":       req.Symbol,
		"tradeMode":    req.TradeMode,
		"buyLeverage":  req.BuyLeverage,
		"sellLeverage": req.SellLeverage,
	}

	resp, err := s.client.doRequest(ctx, "POST", "/v3/private/position/switch-isolated", params, true)
	if err != nil {
		return nil, err
	}

	var result SwitchIsolatedResponse
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal switch isolated response: %w", err)
	}

	return &result, nil
}

func (s *PositionService) SetTradingStop(ctx context.Context, req *SetTradingStopRequest) (*SetTradingStopResponse, error) {
	params := map[string]interface{}{
		"category": req.Category,
		"symbol":   req.Symbol,
	}

	if req.TakeProfit != "" {
		params["takeProfit"] = req.TakeProfit
	}
	if req.StopLoss != "" {
		params["stopLoss"] = req.StopLoss
	}
	if req.TrailingStop != "" {
		params["trailingStop"] = req.TrailingStop
	}
	if req.TpTriggerBy != "" {
		params["tpTriggerBy"] = req.TpTriggerBy
	}
	if req.SlTriggerBy != "" {
		params["slTriggerBy"] = req.SlTriggerBy
	}
	if req.ActivePrice != "" {
		params["activePrice"] = req.ActivePrice
	}
	if req.TpSlMode != "" {
		params["tpslMode"] = req.TpSlMode
	}
	if req.TpSize != "" {
		params["tpSize"] = req.TpSize
	}
	if req.SlSize != "" {
		params["slSize"] = req.SlSize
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
	if req.PositionIdx != 0 {
		params["positionIdx"] = req.PositionIdx
	}

	resp, err := s.client.doRequest(ctx, "POST", "/v3/private/position/trading-stop", params, true)
	if err != nil {
		return nil, err
	}

	var result SetTradingStopResponse
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal set trading stop response: %w", err)
	}

	return &result, nil
}

func (s *PositionService) SetRiskLimit(ctx context.Context, req *SetRiskLimitRequest) (*SetRiskLimitResponse, error) {
	params := map[string]interface{}{
		"category": req.Category,
		"symbol":   req.Symbol,
		"riskId":   req.RiskID,
	}

	if req.PositionIdx != 0 {
		params["positionIdx"] = req.PositionIdx
	}

	resp, err := s.client.doRequest(ctx, "POST", "/v3/private/position/set-risk-limit", params, true)
	if err != nil {
		return nil, err
	}

	var result SetRiskLimitResponse
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal set risk limit response: %w", err)
	}

	return &result, nil
}
