package zoomex

import (
	"context"
	"encoding/json"
	"fmt"
)

// AssetService provides asset, transfer, deposit, and withdrawal API operations.
type AssetService struct {
	client *Client
}

// GetCoinExchangeHistoryRequest filters coin exchange history records.
type GetCoinExchangeHistoryRequest struct {
	FromCoin string `json:"fromCoin,omitempty"`
	ToCoin   string `json:"toCoin,omitempty"`
	Limit    int    `json:"limit,omitempty"`
	Cursor   string `json:"cursor,omitempty"`
}

// CoinExchangeHistoryResponse contains coin exchange history records.
type CoinExchangeHistoryResponse struct {
	OrderBody      []ExchangeRecord `json:"orderBody"`
	NextPageCursor string           `json:"nextPageCursor"`
}

// ExchangeRecord describes a completed coin exchange.
type ExchangeRecord struct {
	FromCoin     string `json:"fromCoin"`
	FromAmount   string `json:"fromAmount"`
	ToCoin       string `json:"toCoin"`
	ToAmount     string `json:"toAmount"`
	ExchangeRate string `json:"exchangeRate"`
	CreatedTime  string `json:"createdTime"`
	ExchangeTxID string `json:"exchangeTxId"`
}

// GetDeliveryRecordRequest filters delivery records.
type GetDeliveryRecordRequest struct {
	Category Category `json:"category"`
	Symbol   string   `json:"symbol,omitempty"`
	ExpDate  string   `json:"expDate,omitempty"`
	Limit    int      `json:"limit,omitempty"`
	Cursor   string   `json:"cursor,omitempty"`
}

// DeliveryRecordResponse contains delivery records.
type DeliveryRecordResponse struct {
	Category       Category         `json:"category"`
	List           []DeliveryRecord `json:"list"`
	NextPageCursor string           `json:"nextPageCursor"`
}

// DeliveryRecord describes a delivered option position.
type DeliveryRecord struct {
	Symbol        string `json:"symbol"`
	Side          string `json:"side"`
	DeliveryTime  string `json:"deliveryTime"`
	Strike        string `json:"strike"`
	Fee           string `json:"fee"`
	Position      string `json:"position"`
	DeliveryPrice string `json:"deliveryPrice"`
	DeliveryRpl   string `json:"deliveryRpl"`
}

// GetSettlementRecordRequest filters settlement records.
type GetSettlementRecordRequest struct {
	Category  Category `json:"category"`
	Symbol    string   `json:"symbol,omitempty"`
	StartTime int64    `json:"startTime,omitempty"`
	EndTime   int64    `json:"endTime,omitempty"`
	Limit     int      `json:"limit,omitempty"`
	Cursor    string   `json:"cursor,omitempty"`
}

// SettlementRecordResponse contains settlement records.
type SettlementRecordResponse struct {
	Category       Category           `json:"category"`
	List           []SettlementRecord `json:"list"`
	NextPageCursor string             `json:"nextPageCursor"`
}

// SettlementRecord describes a session settlement.
type SettlementRecord struct {
	Symbol          string `json:"symbol"`
	Side            string `json:"side"`
	Size            string `json:"size"`
	SessionAvgPrice string `json:"sessionAvgPrice"`
	MarkPrice       string `json:"markPrice"`
	RealisedPnl     string `json:"realisedPnl"`
	CreatedTime     string `json:"createdTime"`
}

// GetAssetInfoRequest specifies the account and optional coin to query.
type GetAssetInfoRequest struct {
	AccountType AccountType `json:"accountType"`
	Coin        string      `json:"coin,omitempty"`
}

// AssetInfoResponse contains spot-asset information.
type AssetInfoResponse struct {
	Spot struct {
		Status string      `json:"status"`
		Assets []AssetInfo `json:"assets"`
	} `json:"spot"`
}

// AssetInfo describes the available, frozen, and withdrawable amount of a coin.
type AssetInfo struct {
	Coin     string `json:"coin"`
	Frozen   string `json:"frozen"`
	Free     string `json:"free"`
	Withdraw string `json:"withdraw"`
}

// GetAllCoinsBalanceRequest specifies the account, member, and optional coin to query.
type GetAllCoinsBalanceRequest struct {
	AccountType AccountType `json:"accountType"`
	MemberID    string      `json:"memberId,omitempty"`
	Coin        string      `json:"coin,omitempty"`
}

// AllCoinsBalanceResponse contains balances for every requested coin.
type AllCoinsBalanceResponse struct {
	AccountType AccountType   `json:"accountType"`
	MemberID    string        `json:"memberId"`
	Balance     []CoinBalance `json:"balance"`
}

// GetSingleCoinBalanceRequest specifies one coin balance to query.
type GetSingleCoinBalanceRequest struct {
	AccountType AccountType `json:"accountType"`
	Coin        string      `json:"coin"`
	MemberID    string      `json:"memberId,omitempty"`
}

// SingleCoinBalanceResponse contains the requested coin balance.
type SingleCoinBalanceResponse struct {
	AccountType AccountType `json:"accountType"`
	BizType     int         `json:"bizType"`
	AccountID   string      `json:"accountId"`
	MemberID    string      `json:"memberId"`
	Balance     CoinBalance `json:"balance"`
}

// GetInternalTransferRecordsRequest filters internal transfer records.
type GetInternalTransferRecordsRequest struct {
	TransferID string         `json:"transferId,omitempty"`
	Coin       string         `json:"coin,omitempty"`
	Status     TransferStatus `json:"status,omitempty"`
	StartTime  int64          `json:"startTime,omitempty"`
	EndTime    int64          `json:"endTime,omitempty"`
	Limit      int            `json:"limit,omitempty"`
	Cursor     string         `json:"cursor,omitempty"`
}

// InternalTransferRecordsResponse contains internal transfer records.
type InternalTransferRecordsResponse struct {
	List           []TransferRecord `json:"list"`
	NextPageCursor string           `json:"nextPageCursor"`
}

// TransferRecord describes an internal transfer.
type TransferRecord struct {
	TransferID      string         `json:"transferId"`
	Coin            string         `json:"coin"`
	Amount          string         `json:"amount"`
	FromAccountType AccountType    `json:"fromAccountType"`
	ToAccountType   AccountType    `json:"toAccountType"`
	Timestamp       string         `json:"timestamp"`
	Status          TransferStatus `json:"status"`
}

// GetSubUIDListResponse contains sub-account member identifiers.
type GetSubUIDListResponse struct {
	SubMemberIds []string `json:"subMemberIds"`
}

// CreateInternalTransferRequest specifies a transfer between the caller's accounts.
type CreateInternalTransferRequest struct {
	TransferID      string      `json:"transferId"`
	Coin            string      `json:"coin"`
	Amount          string      `json:"amount"`
	FromAccountType AccountType `json:"fromAccountType"`
	ToAccountType   AccountType `json:"toAccountType"`
}

// CreateInternalTransferResponse confirms an internal transfer request.
type CreateInternalTransferResponse struct {
	TransferID string `json:"transferId"`
}

// CreateSubaccountTransferRequest specifies a transfer between sub-accounts.
type CreateSubaccountTransferRequest struct {
	TransferID      string      `json:"transferId"`
	Coin            string      `json:"coin"`
	Amount          string      `json:"amount"`
	FromMemberID    string      `json:"fromMemberId"`
	ToMemberID      string      `json:"toMemberId"`
	FromAccountType AccountType `json:"fromAccountType"`
	ToAccountType   AccountType `json:"toAccountType"`
}

// CreateSubaccountTransferResponse confirms a sub-account transfer request.
type CreateSubaccountTransferResponse struct {
	TransferID string `json:"transferId"`
}

// GetDepositRecordsRequest filters deposit records.
type GetDepositRecordsRequest struct {
	Coin      string `json:"coin,omitempty"`
	StartTime int64  `json:"startTime,omitempty"`
	EndTime   int64  `json:"endTime,omitempty"`
	Limit     int    `json:"limit,omitempty"`
	Cursor    string `json:"cursor,omitempty"`
}

// DepositRecordsResponse contains deposit records.
type DepositRecordsResponse struct {
	Rows           []DepositRecord `json:"rows"`
	NextPageCursor string          `json:"nextPageCursor"`
}

// DepositRecord describes a blockchain deposit.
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

// GetWithdrawalRecordsRequest filters withdrawal records.
type GetWithdrawalRecordsRequest struct {
	WithdrawID   string `json:"withdrawId,omitempty"`
	Coin         string `json:"coin,omitempty"`
	WithdrawType int    `json:"withdrawType,omitempty"`
	StartTime    int64  `json:"startTime,omitempty"`
	EndTime      int64  `json:"endTime,omitempty"`
	Limit        int    `json:"limit,omitempty"`
	Cursor       string `json:"cursor,omitempty"`
}

// WithdrawalRecordsResponse contains withdrawal records.
type WithdrawalRecordsResponse struct {
	Rows           []WithdrawalRecord `json:"rows"`
	NextPageCursor string             `json:"nextPageCursor"`
}

// WithdrawalRecord describes a withdrawal request.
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

// GetCoinInfoRequest optionally limits coin metadata to one coin.
type GetCoinInfoRequest struct {
	Coin string `json:"coin,omitempty"`
}

// CoinInfoResponse contains coin and chain metadata.
type CoinInfoResponse struct {
	Rows []CoinInfo `json:"rows"`
}

// CoinInfo describes a coin and its supported chains.
type CoinInfo struct {
	Name         string      `json:"name"`
	Coin         string      `json:"coin"`
	RemainAmount string      `json:"remainAmount"`
	Chains       []ChainInfo `json:"chains"`
}

// ChainInfo describes deposit and withdrawal support for one chain.
type ChainInfo struct {
	ChainType     string `json:"chainType"`
	Confirmation  string `json:"confirmation"`
	WithdrawFee   string `json:"withdrawFee"`
	DepositMin    string `json:"depositMin"`
	WithdrawMin   string `json:"withdrawMin"`
	Chain         string `json:"chain"`
	ChainDeposit  string `json:"chainDeposit"`
	ChainWithdraw string `json:"chainWithdraw"`
	MinAccuracy   string `json:"minAccuracy"`
}

// WithdrawRequest specifies a blockchain withdrawal.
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

// WithdrawResponse contains the identifier of a created withdrawal.
type WithdrawResponse struct {
	ID string `json:"id"`
}

// CancelWithdrawalRequest identifies a withdrawal to cancel.
type CancelWithdrawalRequest struct {
	ID string `json:"id"`
}

// CancelWithdrawalResponse reports the result of a withdrawal cancellation.
type CancelWithdrawalResponse struct {
	Status int `json:"status"`
}

// GetCoinExchangeHistory returns coin exchange records matching req.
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

// GetDeliveryRecord returns delivery records matching req.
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

// GetSettlementRecord returns settlement records matching req.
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

// GetAssetInfo returns asset information for the requested account.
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

// GetAllCoinsBalance returns balances for all requested coins.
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

// GetSingleCoinBalance returns the balance for one coin.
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

// GetInternalTransferRecords returns internal transfer records matching req.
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

// GetSubUIDList returns member identifiers for the caller's sub-accounts.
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

// CreateInternalTransfer creates a transfer between the caller's accounts.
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

// CreateSubaccountTransfer creates a transfer between sub-accounts.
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

// GetDepositRecords returns deposit records matching req.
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

// GetWithdrawalRecords returns withdrawal records matching req.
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

// GetCoinInfo returns metadata for the requested coin or all coins.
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

// Withdraw creates a blockchain withdrawal request.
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

// CancelWithdrawal cancels a pending withdrawal.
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
