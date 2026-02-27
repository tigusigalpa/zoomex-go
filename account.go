package zoomex

import (
	"context"
	"encoding/json"
	"fmt"
)

type AccountService struct {
	client *Client
}

type GetWalletBalanceRequest struct {
	AccountType AccountType `json:"accountType"`
	Coin        string      `json:"coin,omitempty"`
}

type WalletBalanceResponse struct {
	List []WalletBalance `json:"list"`
}

type WalletBalance struct {
	AccountType            AccountType `json:"accountType"`
	AccountLTV             string      `json:"accountLTV"`
	AccountIMRate          string      `json:"accountIMRate"`
	AccountMMRate          string      `json:"accountMMRate"`
	TotalEquity            string      `json:"totalEquity"`
	TotalWalletBalance     string      `json:"totalWalletBalance"`
	TotalMarginBalance     string      `json:"totalMarginBalance"`
	TotalAvailableBalance  string      `json:"totalAvailableBalance"`
	TotalPerpUPL           string      `json:"totalPerpUPL"`
	TotalInitialMargin     string      `json:"totalInitialMargin"`
	TotalMaintenanceMargin string      `json:"totalMaintenanceMargin"`
	Coin                   []CoinBalance `json:"coin"`
}

type CoinBalance struct {
	Coin                string `json:"coin"`
	Equity              string `json:"equity"`
	UsdValue            string `json:"usdValue"`
	WalletBalance       string `json:"walletBalance"`
	AvailableToWithdraw string `json:"availableToWithdraw"`
	AvailableToBorrow   string `json:"availableToBorrow"`
	BorrowAmount        string `json:"borrowAmount"`
	AccruedInterest     string `json:"accruedInterest"`
	TotalOrderIM        string `json:"totalOrderIM"`
	TotalPositionIM     string `json:"totalPositionIM"`
	TotalPositionMM     string `json:"totalPositionMM"`
	UnrealisedPnl       string `json:"unrealisedPnl"`
	CumRealisedPnl      string `json:"cumRealisedPnl"`
	Bonus               string `json:"bonus"`
	CollateralSwitch    bool   `json:"collateralSwitch"`
	MarginCollateral    bool   `json:"marginCollateral"`
	Locked              string `json:"locked"`
}

type GetUpgradeStatusResponse struct {
	UnifiedUpdateStatus struct {
		Status string `json:"status"`
	} `json:"unifiedUpdateStatus"`
}

func (s *AccountService) GetWalletBalance(ctx context.Context, req *GetWalletBalanceRequest) (*WalletBalanceResponse, error) {
	params := map[string]interface{}{
		"accountType": req.AccountType,
	}

	if req.Coin != "" {
		params["coin"] = req.Coin
	}

	resp, err := s.client.doRequest(ctx, "GET", "/v3/private/account/wallet/balance", params, true)
	if err != nil {
		return nil, err
	}

	var result WalletBalanceResponse
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal wallet balance response: %w", err)
	}

	return &result, nil
}

func (s *AccountService) GetUpgradeStatus(ctx context.Context) (*GetUpgradeStatusResponse, error) {
	resp, err := s.client.doRequest(ctx, "GET", "/v3/private/account/upgrade-to-uta", nil, true)
	if err != nil {
		return nil, err
	}

	var result GetUpgradeStatusResponse
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal upgrade status response: %w", err)
	}

	return &result, nil
}
