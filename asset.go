package zoomex

import (
	"context"
	"encoding/json"
	"fmt"
)

type AssetService struct {
	client *Client
}

type GetCoinExchangeHistoryRequest struct {
	FromCoin string `json:"fromCoin,omitempty"`
	ToCoin   string `json:"toCoin,omitempty"`
	Limit    int    `json:"limit,omitempty"`
	Cursor   string `json:"cursor,omitempty"`
}

type CoinExchangeHistoryResponse struct {
	OrderBody      []ExchangeRecord `json:"orderBody"`
	NextPageCursor string           `json:"nextPageCursor"`
}

type ExchangeRecord struct {
	FromCoin       string `json:"fromCoin"`
	FromAmount     string `json:"fromAmount"`
	ToCoin         string `json:"toCoin"`
	ToAmount       string `json:"toAmount"`
	ExchangeRate   string `json:"exchangeRate"`
	CreatedTime    string `json:"createdTime"`
	ExchangeTxID   string `json:"exchangeTxId"`
}

type GetDeliveryRecordRequest struct {
	Category  Category `json:"category"`
	Symbol    string   `json:"symbol,omitempty"`
	ExpDate   string   `json:"expDate,omitempty"`
	Limit     int      `json:"limit,omitempty"`
	Cursor    string   `json:"cursor,omitempty"`
}

type DeliveryRecordResponse struct {
	Category       Category         `json:"category"`
	List           []DeliveryRecord `json:"list"`
	NextPageCursor string           `json:"nextPageCursor"`
}

type DeliveryRecord struct {
	Symbol         string `json:"symbol"`
	Side           string `json:"side"`
	DeliveryTime   string `json:"deliveryTime"`
	Strike         string `json:"strike"`
	Fee            string `json:"fee"`
	Position       string `json:"position"`
	DeliveryPrice  string `json:"deliveryPrice"`
	DeliveryRpl    string `json:"deliveryRpl"`
}

type GetSettlementRecordRequest struct {
	Category  Category `json:"category"`
	Symbol    string   `json:"symbol,omitempty"`
	StartTime int64    `json:"startTime,omitempty"`
	EndTime   int64    `json:"endTime,omitempty"`
	Limit     int      `json:"limit,omitempty"`
	Cursor    string   `json:"cursor,omitempty"`
}

type SettlementRecordResponse struct {
	Category       Category           `json:"category"`
	List           []SettlementRecord `json:"list"`
	NextPageCursor string             `json:"nextPageCursor"`
}

type SettlementRecord struct {
	Symbol         string `json:"symbol"`
	Side           string `json:"side"`
	Size           string `json:"size"`
	SessionAvgPrice string `json:"sessionAvgPrice"`
	MarkPrice      string `json:"markPrice"`
	RealisedPnl    string `json:"realisedPnl"`
	CreatedTime    string `json:"createdTime"`
}

type GetAssetInfoRequest struct {
	AccountType AccountType `json:"accountType"`
	Coin        string      `json:"coin,omitempty"`
}

type AssetInfoResponse struct {
	Spot struct {
		Status            string `json:"status"`
		Assets            []AssetInfo `json:"assets"`
	} `json:"spot"`
}

type AssetInfo struct {
	Coin            string `json:"coin"`
	Frozen          string `json:"frozen"`
	Free            string `json:"free"`
	Withdraw        string `json:"withdraw"`
}

type GetAllCoinsBalanceRequest struct {
	AccountType AccountType `json:"accountType"`
	MemberID    string      `json:"memberId,omitempty"`
	Coin        string      `json:"coin,omitempty"`
}

type AllCoinsBalanceResponse struct {
	AccountType AccountType   `json:"accountType"`
	MemberID    string        `json:"memberId"`
	Balance     []CoinBalance `json:"balance"`
}

type GetSingleCoinBalanceRequest struct {
	AccountType AccountType `json:"accountType"`
	Coin        string      `json:"coin"`
	MemberID    string      `json:"memberId,omitempty"`
}

type SingleCoinBalanceResponse struct {
	AccountType AccountType `json:"accountType"`
	BizType     int         `json:"bizType"`
	AccountID   string      `json:"accountId"`
	MemberID    string      `json:"memberId"`
	Balance     CoinBalance `json:"balance"`
}

type GetInternalTransferRecordsRequest struct {
	TransferID string         `json:"transferId,omitempty"`
	Coin       string         `json:"coin,omitempty"`
	Status     TransferStatus `json:"status,omitempty"`
	StartTime  int64          `json:"startTime,omitempty"`
	EndTime    int64          `json:"endTime,omitempty"`
	Limit      int            `json:"limit,omitempty"`
	Cursor     string         `json:"cursor,omitempty"`
}

type InternalTransferRecordsResponse struct {
	List           []TransferRecord `json:"list"`
	NextPageCursor string           `json:"nextPageCursor"`
}

type TransferRecord struct {
	TransferID      string         `json:"transferId"`
	Coin            string         `json:"coin"`
	Amount          string         `json:"amount"`
	FromAccountType AccountType    `json:"fromAccountType"`
	ToAccountType   AccountType    `json:"toAccountType"`
	Timestamp       string         `json:"timestamp"`
	Status          TransferStatus `json:"status"`
}

type GetSubUIDListResponse struct {
	SubMemberIds []string `json:"subMemberIds"`
}

type CreateInternalTransferRequest struct {
	TransferID      string      `json:"transferId"`
	Coin            string      `json:"coin"`
	Amount          string      `json:"amount"`
	FromAccountType AccountType `json:"fromAccountType"`
	ToAccountType   AccountType `json:"toAccountType"`
}

type CreateInternalTransferResponse struct {
	TransferID string `json:"transferId"`
}

type CreateSubaccountTransferRequest struct {
	TransferID      string      `json:"transferId"`
	Coin            string      `json:"coin"`
	Amount          string      `json:"amount"`
	FromMemberID    string      `json:"fromMemberId"`
	ToMemberID      string      `json:"toMemberId"`
	FromAccountType AccountType `json:"fromAccountType"`
	ToAccountType   AccountType `json:"toAccountType"`
}

type CreateSubaccountTransferResponse struct {
	TransferID string `json:"transferId"`
}

type GetDepositRecordsRequest struct {
	Coin      string        `json:"coin,omitempty"`
	StartTime int64         `json:"startTime,omitempty"`
	EndTime   int64         `json:"endTime,omitempty"`
	Limit     int           `json:"limit,omitempty"`
	Cursor    string        `json:"cursor,omitempty"`
}

type DepositRecordsResponse struct {
	Rows           []DepositRecord `json:"rows"`
	NextPageCursor string          `json:"nextPageCursor"`
}

type DepositRecord struct {
	Coin          string        `json:"coin"`
	Chain         string        `json:"chain"`
	Amount        string        `json:"amount"`
	TxID          string        `json:"txID"`
	Status        DepositStatus `json:"status"`
	ToAddress     string        `json:"toAddress"`
	Tag           string        `json:"tag"`
	DepositFee    string        `json:"depositFee"`
	SuccessAt     string        `json:"successAt"`
	Confirmations string        `json:"confirmations"`
	TxIndex       string        `json:"txIndex"`
	BlockHash     string        `json:"blockHash"`
}

type GetWithdrawalRecordsRequest struct {
	WithdrawID   string         `json:"withdrawId,omitempty"`
	Coin         string         `json:"coin,omitempty"`
	WithdrawType int            `json:"withdrawType,omitempty"`
	StartTime    int64          `json:"startTime,omitempty"`
	EndTime      int64          `json:"endTime,omitempty"`
	Limit        int            `json:"limit,omitempty"`
	Cursor       string         `json:"cursor,omitempty"`
}

type WithdrawalRecordsResponse struct {
	Rows           []WithdrawalRecord `json:"rows"`
	NextPageCursor string             `json:"nextPageCursor"`
}

type WithdrawalRecord struct {
	WithdrawID   string         `json:"withdrawId"`
	TxID         string         `json:"txID"`
	WithdrawType int            `json:"withdrawType"`
	Coin         string         `json:"coin"`
	Chain        string         `json:"chain"`
	Amount       string         `json:"amount"`
	WithdrawFee  string         `json:"withdrawFee"`
	Status       WithdrawStatus `json:"status"`
	ToAddress    string         `json:"toAddress"`
	Tag          string         `json:"tag"`
	CreateTime   string         `json:"createTime"`
	UpdateTime   string         `json:"updateTime"`
}

type GetCoinInfoRequest struct {
	Coin string `json:"coin,omitempty"`
}

type CoinInfoResponse struct {
	Rows []CoinInfo `json:"rows"`
}

type CoinInfo struct {
	Name           string       `json:"name"`
	Coin           string       `json:"coin"`
	RemainAmount   string       `json:"remainAmount"`
	Chains         []ChainInfo  `json:"chains"`
}

type ChainInfo struct {
	ChainType              string `json:"chainType"`
	Confirmation           string `json:"confirmation"`
	WithdrawFee            string `json:"withdrawFee"`
	DepositMin             string `json:"depositMin"`
	WithdrawMin            string `json:"withdrawMin"`
	Chain                  string `json:"chain"`
	ChainDeposit           string `json:"chainDeposit"`
	ChainWithdraw          string `json:"chainWithdraw"`
	MinAccuracy            string `json:"minAccuracy"`
}

type WithdrawRequest struct {
	Coin        string      `json:"coin"`
	Chain       string      `json:"chain"`
	Address     string      `json:"address"`
	Tag         string      `json:"tag,omitempty"`
	Amount      string      `json:"amount"`
	Timestamp   int64       `json:"timestamp"`
	ForceChain  int         `json:"forceChain,omitempty"`
	AccountType AccountType `json:"accountType,omitempty"`
}

type WithdrawResponse struct {
	ID string `json:"id"`
}

type CancelWithdrawalRequest struct {
	ID string `json:"id"`
}

type CancelWithdrawalResponse struct {
	Status int `json:"status"`
}

func (s *AssetService) GetCoinExchangeHistory(ctx context.Context, req *GetCoinExchangeHistoryRequest) (*CoinExchangeHistoryResponse, error) {
	params := map[string]interface{}{}

	if req.FromCoin != "" {
		params["fromCoin"] = req.FromCoin
	}
	if req.ToCoin != "" {
		params["toCoin"] = req.ToCoin
	}
	if req.Limit > 0 {
		params["limit"] = req.Limit
	}
	if req.Cursor != "" {
		params["cursor"] = req.Cursor
	}

	resp, err := s.client.doRequest(ctx, "GET", "/v3/private/asset/exchange/order-record", params, true)
	if err != nil {
		return nil, err
	}

	var result CoinExchangeHistoryResponse
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal coin exchange history response: %w", err)
	}

	return &result, nil
}

func (s *AssetService) GetDeliveryRecord(ctx context.Context, req *GetDeliveryRecordRequest) (*DeliveryRecordResponse, error) {
	params := map[string]interface{}{
		"category": req.Category,
	}

	if req.Symbol != "" {
		params["symbol"] = req.Symbol
	}
	if req.ExpDate != "" {
		params["expDate"] = req.ExpDate
	}
	if req.Limit > 0 {
		params["limit"] = req.Limit
	}
	if req.Cursor != "" {
		params["cursor"] = req.Cursor
	}

	resp, err := s.client.doRequest(ctx, "GET", "/v3/private/asset/delivery-record", params, true)
	if err != nil {
		return nil, err
	}

	var result DeliveryRecordResponse
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal delivery record response: %w", err)
	}

	return &result, nil
}

func (s *AssetService) GetSettlementRecord(ctx context.Context, req *GetSettlementRecordRequest) (*SettlementRecordResponse, error) {
	params := map[string]interface{}{
		"category": req.Category,
	}

	if req.Symbol != "" {
		params["symbol"] = req.Symbol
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

	resp, err := s.client.doRequest(ctx, "GET", "/v3/private/asset/settlement-record", params, true)
	if err != nil {
		return nil, err
	}

	var result SettlementRecordResponse
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal settlement record response: %w", err)
	}

	return &result, nil
}

func (s *AssetService) GetAssetInfo(ctx context.Context, req *GetAssetInfoRequest) (*AssetInfoResponse, error) {
	params := map[string]interface{}{
		"accountType": req.AccountType,
	}

	if req.Coin != "" {
		params["coin"] = req.Coin
	}

	resp, err := s.client.doRequest(ctx, "GET", "/v3/private/asset/transfer/query-asset-info", params, true)
	if err != nil {
		return nil, err
	}

	var result AssetInfoResponse
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal asset info response: %w", err)
	}

	return &result, nil
}

func (s *AssetService) GetAllCoinsBalance(ctx context.Context, req *GetAllCoinsBalanceRequest) (*AllCoinsBalanceResponse, error) {
	params := map[string]interface{}{
		"accountType": req.AccountType,
	}

	if req.MemberID != "" {
		params["memberId"] = req.MemberID
	}
	if req.Coin != "" {
		params["coin"] = req.Coin
	}

	resp, err := s.client.doRequest(ctx, "GET", "/v3/private/asset/transfer/query-account-coins-balance", params, true)
	if err != nil {
		return nil, err
	}

	var result AllCoinsBalanceResponse
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal all coins balance response: %w", err)
	}

	return &result, nil
}

func (s *AssetService) GetSingleCoinBalance(ctx context.Context, req *GetSingleCoinBalanceRequest) (*SingleCoinBalanceResponse, error) {
	params := map[string]interface{}{
		"accountType": req.AccountType,
		"coin":        req.Coin,
	}

	if req.MemberID != "" {
		params["memberId"] = req.MemberID
	}

	resp, err := s.client.doRequest(ctx, "GET", "/v3/private/asset/transfer/query-account-coin-balance", params, true)
	if err != nil {
		return nil, err
	}

	var result SingleCoinBalanceResponse
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal single coin balance response: %w", err)
	}

	return &result, nil
}

func (s *AssetService) GetInternalTransferRecords(ctx context.Context, req *GetInternalTransferRecordsRequest) (*InternalTransferRecordsResponse, error) {
	params := map[string]interface{}{}

	if req.TransferID != "" {
		params["transferId"] = req.TransferID
	}
	if req.Coin != "" {
		params["coin"] = req.Coin
	}
	if req.Status != "" {
		params["status"] = req.Status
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

	resp, err := s.client.doRequest(ctx, "GET", "/v3/private/asset/transfer/query-inter-transfer-list", params, true)
	if err != nil {
		return nil, err
	}

	var result InternalTransferRecordsResponse
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal internal transfer records response: %w", err)
	}

	return &result, nil
}

func (s *AssetService) GetSubUIDList(ctx context.Context) (*GetSubUIDListResponse, error) {
	resp, err := s.client.doRequest(ctx, "GET", "/v3/private/asset/transfer/query-sub-member-list", nil, true)
	if err != nil {
		return nil, err
	}

	var result GetSubUIDListResponse
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal sub UID list response: %w", err)
	}

	return &result, nil
}

func (s *AssetService) CreateInternalTransfer(ctx context.Context, req *CreateInternalTransferRequest) (*CreateInternalTransferResponse, error) {
	params := map[string]interface{}{
		"transferId":      req.TransferID,
		"coin":            req.Coin,
		"amount":          req.Amount,
		"fromAccountType": req.FromAccountType,
		"toAccountType":   req.ToAccountType,
	}

	resp, err := s.client.doRequest(ctx, "POST", "/v3/private/asset/transfer/inter-transfer", params, true)
	if err != nil {
		return nil, err
	}

	var result CreateInternalTransferResponse
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal create internal transfer response: %w", err)
	}

	return &result, nil
}

func (s *AssetService) CreateSubaccountTransfer(ctx context.Context, req *CreateSubaccountTransferRequest) (*CreateSubaccountTransferResponse, error) {
	params := map[string]interface{}{
		"transferId":      req.TransferID,
		"coin":            req.Coin,
		"amount":          req.Amount,
		"fromMemberId":    req.FromMemberID,
		"toMemberId":      req.ToMemberID,
		"fromAccountType": req.FromAccountType,
		"toAccountType":   req.ToAccountType,
	}

	resp, err := s.client.doRequest(ctx, "POST", "/v3/private/asset/transfer/sub-member-transfer", params, true)
	if err != nil {
		return nil, err
	}

	var result CreateSubaccountTransferResponse
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal create subaccount transfer response: %w", err)
	}

	return &result, nil
}

func (s *AssetService) GetDepositRecords(ctx context.Context, req *GetDepositRecordsRequest) (*DepositRecordsResponse, error) {
	params := map[string]interface{}{}

	if req.Coin != "" {
		params["coin"] = req.Coin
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

	resp, err := s.client.doRequest(ctx, "GET", "/v3/private/asset/deposit/query-record", params, true)
	if err != nil {
		return nil, err
	}

	var result DepositRecordsResponse
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal deposit records response: %w", err)
	}

	return &result, nil
}

func (s *AssetService) GetWithdrawalRecords(ctx context.Context, req *GetWithdrawalRecordsRequest) (*WithdrawalRecordsResponse, error) {
	params := map[string]interface{}{}

	if req.WithdrawID != "" {
		params["withdrawId"] = req.WithdrawID
	}
	if req.Coin != "" {
		params["coin"] = req.Coin
	}
	if req.WithdrawType > 0 {
		params["withdrawType"] = req.WithdrawType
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

	resp, err := s.client.doRequest(ctx, "GET", "/v3/private/asset/withdraw/query-record", params, true)
	if err != nil {
		return nil, err
	}

	var result WithdrawalRecordsResponse
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal withdrawal records response: %w", err)
	}

	return &result, nil
}

func (s *AssetService) GetCoinInfo(ctx context.Context, req *GetCoinInfoRequest) (*CoinInfoResponse, error) {
	params := map[string]interface{}{}

	if req.Coin != "" {
		params["coin"] = req.Coin
	}

	resp, err := s.client.doRequest(ctx, "GET", "/v3/private/asset/coin/query-info", params, true)
	if err != nil {
		return nil, err
	}

	var result CoinInfoResponse
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal coin info response: %w", err)
	}

	return &result, nil
}

func (s *AssetService) Withdraw(ctx context.Context, req *WithdrawRequest) (*WithdrawResponse, error) {
	params := map[string]interface{}{
		"coin":      req.Coin,
		"chain":     req.Chain,
		"address":   req.Address,
		"amount":    req.Amount,
		"timestamp": req.Timestamp,
	}

	if req.Tag != "" {
		params["tag"] = req.Tag
	}
	if req.ForceChain > 0 {
		params["forceChain"] = req.ForceChain
	}
	if req.AccountType != "" {
		params["accountType"] = req.AccountType
	}

	resp, err := s.client.doRequest(ctx, "POST", "/v3/private/asset/withdraw/create", params, true)
	if err != nil {
		return nil, err
	}

	var result WithdrawResponse
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal withdraw response: %w", err)
	}

	return &result, nil
}

func (s *AssetService) CancelWithdrawal(ctx context.Context, req *CancelWithdrawalRequest) (*CancelWithdrawalResponse, error) {
	params := map[string]interface{}{
		"id": req.ID,
	}

	resp, err := s.client.doRequest(ctx, "POST", "/v3/private/asset/withdraw/cancel", params, true)
	if err != nil {
		return nil, err
	}

	var result CancelWithdrawalResponse
	if err := json.Unmarshal(resp.Result, &result); err != nil {
		return nil, fmt.Errorf("failed to unmarshal cancel withdrawal response: %w", err)
	}

	return &result, nil
}
