package zoomex

import (
	"context"
	"encoding/json"
	"fmt"
)

// PositionService provides position and margin-management API operations.
type PositionService struct {
	client *Client
}

// GetPositionInfoRequest filters open positions.
type GetPositionInfoRequest struct {
	Category   Category `json:"category"`
	Symbol     string   `json:"symbol,omitempty"`
	BaseCoin   string   `json:"baseCoin,omitempty"`
	SettleCoin string   `json:"settleCoin,omitempty"`
	Limit      int      `json:"limit,omitempty"`
	Cursor     string   `json:"cursor,omitempty"`
}

// PositionInfoResponse contains positions and a pagination cursor.
type PositionInfoResponse struct {
	Category       Category   `json:"category"`
	List           []Position `json:"list"`
	NextPageCursor string     `json:"nextPageCursor"`
}

// Position describes an open or recently closed position.
type Position struct {
	PositionIdx      int      `json:"positionIdx"`
	RiskID           int      `json:"riskId"`
	RiskLimitValue   string   `json:"riskLimitValue"`
	Symbol           string   `json:"symbol"`
	Side             string   `json:"side"`
	Size             string   `json:"size"`
	AvgPrice         string   `json:"avgPrice"`
	PositionValue    string   `json:"positionValue"`
	TradeMode        int      `json:"tradeMode"`
	PositionStatus   string   `json:"positionStatus"`
	AutoAddMargin    int      `json:"autoAddMargin"`
	AdlRankIndicator int      `json:"adlRankIndicator"`
	Leverage         string   `json:"leverage"`
	PositionBalance  string   `json:"positionBalance"`
	MarkPrice        string   `json:"markPrice"`
	LiqPrice         string   `json:"liqPrice"`
	BustPrice        string   `json:"bustPrice"`
	PositionMM       string   `json:"positionMM"`
	PositionIM       string   `json:"positionIM"`
	TpSlMode         TpSlMode `json:"tpslMode"`
	TakeProfit       string   `json:"takeProfit"`
	StopLoss         string   `json:"stopLoss"`
	TrailingStop     string   `json:"trailingStop"`
	UnrealisedPnl    string   `json:"unrealisedPnl"`
	CumRealisedPnl   string   `json:"cumRealisedPnl"`
	CreatedTime      string   `json:"createdTime"`
	UpdatedTime      string   `json:"updatedTime"`
}

// SetLeverageRequest specifies the leverage for a market.
type SetLeverageRequest struct {
	Category     Category `json:"category"`
	Symbol       string   `json:"symbol"`
	BuyLeverage  string   `json:"buyLeverage"`
	SellLeverage string   `json:"sellLeverage"`
}

// SetLeverageResponse confirms the leverage configured for a market.
type SetLeverageResponse struct {
	Category     Category `json:"category"`
	Symbol       string   `json:"symbol"`
	BuyLeverage  string   `json:"buyLeverage"`
	SellLeverage string   `json:"sellLeverage"`
}

// SwitchIsolatedRequest specifies a market margin mode and leverage.
type SwitchIsolatedRequest struct {
	Category     Category   `json:"category"`
	Symbol       string     `json:"symbol"`
	TradeMode    MarginMode `json:"tradeMode"`
	BuyLeverage  string     `json:"buyLeverage"`
	SellLeverage string     `json:"sellLeverage"`
}

// SwitchIsolatedResponse confirms a legacy isolated-margin mode request.
type SwitchIsolatedResponse struct {
	Category Category `json:"category"`
	Symbol   string   `json:"symbol"`
}

// SetMarginModeRequest configures the account margin mode used by the V3 API.
type SetMarginModeRequest struct {
	SetMarginMode MarginMode `json:"setMarginMode"`
}

// SetMarginModeResponse contains reasons a margin-mode change could not be applied.
type SetMarginModeResponse struct {
	Reasons []struct {
		ReasonCode string `json:"reasonCode"`
		ReasonMsg  string `json:"reasonMsg"`
	} `json:"reasons"`
}

// SetTradingStopRequest specifies take-profit, stop-loss, or trailing-stop settings.
type SetTradingStopRequest struct {
	Category     Category `json:"category"`
	Symbol       string   `json:"symbol"`
	TakeProfit   string   `json:"takeProfit,omitempty"`
	StopLoss     string   `json:"stopLoss,omitempty"`
	TrailingStop string   `json:"trailingStop,omitempty"`
	TpTriggerBy  string   `json:"tpTriggerBy,omitempty"`
	SlTriggerBy  string   `json:"slTriggerBy,omitempty"`
	ActivePrice  string   `json:"activePrice,omitempty"`
	TpSlMode     TpSlMode `json:"tpslMode,omitempty"`
	TpSize       string   `json:"tpSize,omitempty"`
	SlSize       string   `json:"slSize,omitempty"`
	TpLimitPrice string   `json:"tpLimitPrice,omitempty"`
	SlLimitPrice string   `json:"slLimitPrice,omitempty"`
	TpOrderType  string   `json:"tpOrderType,omitempty"`
	SlOrderType  string   `json:"slOrderType,omitempty"`
	PositionIdx  int      `json:"positionIdx,omitempty"`
}

// SetTradingStopResponse confirms a trading-stop update.
type SetTradingStopResponse struct {
	Category Category `json:"category"`
	Symbol   string   `json:"symbol"`
}

// SetRiskLimitRequest specifies a legacy risk-limit change.
type SetRiskLimitRequest struct {
	Category    Category `json:"category"`
	Symbol      string   `json:"symbol"`
	RiskID      int      `json:"riskId"`
	PositionIdx int      `json:"positionIdx,omitempty"`
}

// SetRiskLimitResponse confirms a legacy risk-limit change.
type SetRiskLimitResponse struct {
	Category Category `json:"category"`
	RiskID   int      `json:"riskId"`
}

// ConfirmNewRiskLimitRequest confirms a risk-limit adjustment after Zoomex has
// marked a position reduce-only.
type ConfirmNewRiskLimitRequest struct {
	Category Category `json:"category"`
	Symbol   string   `json:"symbol"`
}

// ConfirmNewRiskLimitResponse confirms a pending maintenance-margin update.
type ConfirmNewRiskLimitResponse struct{}

// GetPositionInfo returns positions matching req.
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

	resp, err := s.client.doRequest(ctx, "GET", "/cloud/trade/v3/position/list", params, true)
	if err != nil {
		return nil, err
	}

	var result PositionInfoResponse
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal position info response: %w", err)
	}

	return &result, nil
}

// SetLeverage configures buy and sell leverage for a market.
func (s *PositionService) SetLeverage(ctx context.Context, req *SetLeverageRequest) (*SetLeverageResponse, error) {
	params := map[string]interface{}{
		"category":     req.Category,
		"symbol":       req.Symbol,
		"buyLeverage":  req.BuyLeverage,
		"sellLeverage": req.SellLeverage,
	}

	resp, err := s.client.doRequest(ctx, "POST", "/cloud/trade/v3/position/set-leverage", params, true)
	if err != nil {
		return nil, err
	}

	var result SetLeverageResponse
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal set leverage response: %w", err)
	}

	return &result, nil
}

// SwitchIsolated applies a legacy margin-mode request through SetMarginMode.
func (s *PositionService) SwitchIsolated(ctx context.Context, req *SwitchIsolatedRequest) (*SwitchIsolatedResponse, error) {
	if _, err := s.SetMarginMode(ctx, &SetMarginModeRequest{SetMarginMode: req.TradeMode}); err != nil {
		return nil, err
	}
	return &SwitchIsolatedResponse{Category: req.Category, Symbol: req.Symbol}, nil
}

// SetMarginMode sets the account-wide isolated or cross margin mode.
func (s *PositionService) SetMarginMode(ctx context.Context, req *SetMarginModeRequest) (*SetMarginModeResponse, error) {
	params := map[string]interface{}{"setMarginMode": req.SetMarginMode}
	resp, err := s.client.doRequest(ctx, "POST", "/cloud/trade/v3/position/set-margin-mode", params, true)
	if err != nil {
		return nil, err
	}

	var result SetMarginModeResponse
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal set margin mode response: %w", err)
	}
	return &result, nil
}

// SetTradingStop configures take-profit, stop-loss, and trailing-stop settings.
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
	params["positionIdx"] = req.PositionIdx

	resp, err := s.client.doRequest(ctx, "POST", "/cloud/trade/v3/position/trading-stop", params, true)
	if err != nil {
		return nil, err
	}

	var result SetTradingStopResponse
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal set trading stop response: %w", err)
	}

	return &result, nil
}

// SetRiskLimit returns an error because the current Zoomex V3 API retired this operation.
func (s *PositionService) SetRiskLimit(ctx context.Context, req *SetRiskLimitRequest) (*SetRiskLimitResponse, error) {
	return nil, fmt.Errorf("SetRiskLimit is no longer supported by Zoomex V3; use ConfirmNewRiskLimit after adjusting the position")
}

// ConfirmNewRiskLimit confirms that a reduce-only risk-limit adjustment is complete.
func (s *PositionService) ConfirmNewRiskLimit(ctx context.Context, req *ConfirmNewRiskLimitRequest) (*ConfirmNewRiskLimitResponse, error) {
	params := map[string]interface{}{"category": req.Category, "symbol": req.Symbol}
	resp, err := s.client.doRequest(ctx, "POST", "/cloud/trade/v3/position/confirm-pending-mmr", params, true)
	if err != nil {
		return nil, err
	}

	var result ConfirmNewRiskLimitResponse
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal confirm new risk limit response: %w", err)
	}
	return &result, nil
}
