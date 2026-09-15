package zoomex

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newServiceTestClient(t *testing.T) *Client {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"retCode":0,"retMsg":"OK","result":{},"retExtInfo":{},"time":1}`))
	}))
	t.Cleanup(server.Close)

	return NewClient(
		WithBaseURL(server.URL),
		WithHTTPClient(server.Client()),
		WithAPIKey("test-api-key"),
		WithSecretKey("test-secret-key"),
	)
}

func requireServiceCall(t *testing.T, name string, call func() error) {
	t.Helper()
	if err := call(); err != nil {
		t.Fatalf("%s() error = %v", name, err)
	}
}

func TestAccountServiceRequests(t *testing.T) {
	client := newServiceTestClient(t)
	ctx := context.Background()

	requireServiceCall(t, "GetWalletBalance", func() error {
		_, err := client.Account.GetWalletBalance(ctx, &GetWalletBalanceRequest{
			AccountType: AccountTypeUnified,
			Coin:        "USDT",
		})
		return err
	})
	if _, err := client.Account.GetUpgradeStatus(ctx); err == nil {
		t.Fatal("GetUpgradeStatus() error = nil, want unsupported-operation error")
	}
}

func TestAssetServiceRequests(t *testing.T) {
	client := newServiceTestClient(t)
	ctx := context.Background()
	calls := []struct {
		name string
		call func() error
	}{
		{
			name: "GetCoinExchangeHistory",
			call: func() error {
				_, err := client.Asset.GetCoinExchangeHistory(ctx, &GetCoinExchangeHistoryRequest{FromCoin: "BTC", ToCoin: "USDT", Limit: 1, Cursor: "cursor"})
				return err
			},
		},
		{
			name: "GetDeliveryRecord",
			call: func() error {
				_, err := client.Asset.GetDeliveryRecord(ctx, &GetDeliveryRecordRequest{Category: CategoryOption, Symbol: "BTC-30DEC", ExpDate: "30DEC", Limit: 1, Cursor: "cursor"})
				return err
			},
		},
		{
			name: "GetSettlementRecord",
			call: func() error {
				_, err := client.Asset.GetSettlementRecord(ctx, &GetSettlementRecordRequest{Category: CategoryLinear, Symbol: "BTCUSDT", StartTime: 1, EndTime: 2, Limit: 1, Cursor: "cursor"})
				return err
			},
		},
		{
			name: "GetAssetInfo",
			call: func() error {
				_, err := client.Asset.GetAssetInfo(ctx, &GetAssetInfoRequest{AccountType: AccountTypeSpot, Coin: "BTC"})
				return err
			},
		},
		{
			name: "GetAllCoinsBalance",
			call: func() error {
				_, err := client.Asset.GetAllCoinsBalance(ctx, &GetAllCoinsBalanceRequest{AccountType: AccountTypeUnified, MemberID: "member", Coin: "USDT"})
				return err
			},
		},
		{
			name: "GetSingleCoinBalance",
			call: func() error {
				_, err := client.Asset.GetSingleCoinBalance(ctx, &GetSingleCoinBalanceRequest{AccountType: AccountTypeUnified, Coin: "USDT", MemberID: "member"})
				return err
			},
		},
		{
			name: "GetInternalTransferRecords",
			call: func() error {
				_, err := client.Asset.GetInternalTransferRecords(ctx, &GetInternalTransferRecordsRequest{TransferID: "transfer", Coin: "USDT", Status: TransferStatusSuccess, StartTime: 1, EndTime: 2, Limit: 1, Cursor: "cursor"})
				return err
			},
		},
		{
			name: "GetSubUIDList",
			call: func() error {
				_, err := client.Asset.GetSubUIDList(ctx)
				return err
			},
		},
		{
			name: "CreateInternalTransfer",
			call: func() error {
				_, err := client.Asset.CreateInternalTransfer(ctx, &CreateInternalTransferRequest{TransferID: "transfer", Coin: "USDT", Amount: "1", FromAccountType: AccountTypeSpot, ToAccountType: AccountTypeUnified})
				return err
			},
		},
		{
			name: "CreateSubaccountTransfer",
			call: func() error {
				_, err := client.Asset.CreateSubaccountTransfer(ctx, &CreateSubaccountTransferRequest{TransferID: "transfer", Coin: "USDT", Amount: "1", FromMemberID: "from", ToMemberID: "to", FromAccountType: AccountTypeSpot, ToAccountType: AccountTypeUnified})
				return err
			},
		},
		{
			name: "GetDepositRecords",
			call: func() error {
				_, err := client.Asset.GetDepositRecords(ctx, &GetDepositRecordsRequest{Coin: "USDT", StartTime: 1, EndTime: 2, Limit: 1, Cursor: "cursor"})
				return err
			},
		},
		{
			name: "GetWithdrawalRecords",
			call: func() error {
				_, err := client.Asset.GetWithdrawalRecords(ctx, &GetWithdrawalRecordsRequest{WithdrawID: "withdrawal", Coin: "USDT", WithdrawType: 1, StartTime: 1, EndTime: 2, Limit: 1, Cursor: "cursor"})
				return err
			},
		},
		{
			name: "GetCoinInfo",
			call: func() error {
				_, err := client.Asset.GetCoinInfo(ctx, &GetCoinInfoRequest{Coin: "USDT"})
				return err
			},
		},
		{
			name: "Withdraw",
			call: func() error {
				_, err := client.Asset.Withdraw(ctx, &WithdrawRequest{Coin: "USDT", Chain: "ETH", Address: "0x123", Tag: "tag", Amount: "1", Timestamp: 1, ForceChain: 1, AccountType: AccountTypeFund})
				return err
			},
		},
		{
			name: "CancelWithdrawal",
			call: func() error {
				_, err := client.Asset.CancelWithdrawal(ctx, &CancelWithdrawalRequest{ID: "withdrawal"})
				return err
			},
		},
	}

	for _, test := range calls {
		t.Run(test.name, func(t *testing.T) {
			requireServiceCall(t, test.name, test.call)
		})
	}
}

func TestMarketServiceOptionalRequests(t *testing.T) {
	client := newServiceTestClient(t)
	ctx := context.Background()
	calls := []struct {
		name string
		call func() error
	}{
		{
			name: "GetKline",
			call: func() error {
				_, err := client.Market.GetKline(ctx, &GetKlineRequest{Category: CategoryLinear, Symbol: "BTCUSDT", Interval: Interval1m, Start: 1, End: 2, Limit: 1})
				return err
			},
		},
		{
			name: "GetMarkPriceKline",
			call: func() error {
				_, err := client.Market.GetMarkPriceKline(ctx, &GetKlineRequest{Category: CategoryLinear, Symbol: "BTCUSDT", Interval: Interval1m, Start: 1, End: 2, Limit: 1})
				return err
			},
		},
		{
			name: "GetIndexPriceKline",
			call: func() error {
				_, err := client.Market.GetIndexPriceKline(ctx, &GetKlineRequest{Category: CategoryLinear, Symbol: "BTCUSDT", Interval: Interval1m, Start: 1, End: 2, Limit: 1})
				return err
			},
		},
		{
			name: "GetPremiumIndexPriceKline",
			call: func() error {
				_, err := client.Market.GetPremiumIndexPriceKline(ctx, &GetKlineRequest{Category: CategoryLinear, Symbol: "BTCUSDT", Interval: Interval1m, Start: 1, End: 2, Limit: 1})
				return err
			},
		},
		{
			name: "GetInstrumentsInfo",
			call: func() error {
				_, err := client.Market.GetInstrumentsInfo(ctx, &GetInstrumentsInfoRequest{Category: CategoryLinear, Symbol: "BTCUSDT", Status: "Trading", BaseCoin: "BTC", Limit: 1, Cursor: "cursor"})
				return err
			},
		},
		{
			name: "GetOrderbook",
			call: func() error {
				_, err := client.Market.GetOrderbook(ctx, &GetOrderbookRequest{Category: CategoryLinear, Symbol: "BTCUSDT", Limit: 1})
				return err
			},
		},
		{
			name: "GetTickers",
			call: func() error {
				_, err := client.Market.GetTickers(ctx, &GetTickersRequest{Category: CategoryLinear, Symbol: "BTCUSDT"})
				return err
			},
		},
		{
			name: "GetFundingRateHistory",
			call: func() error {
				_, err := client.Market.GetFundingRateHistory(ctx, &GetFundingRateHistoryRequest{Category: CategoryLinear, Symbol: "BTCUSDT", StartTime: 1, EndTime: 2, Limit: 1})
				return err
			},
		},
		{
			name: "GetPublicTradingHistory",
			call: func() error {
				_, err := client.Market.GetPublicTradingHistory(ctx, &GetPublicTradingHistoryRequest{Category: CategoryLinear, Symbol: "BTCUSDT", Limit: 1})
				return err
			},
		},
		{
			name: "GetRiskLimit",
			call: func() error {
				_, err := client.Market.GetRiskLimit(ctx, &GetRiskLimitRequest{Category: CategoryLinear, Symbol: "BTCUSDT"})
				return err
			},
		},
	}

	for _, test := range calls {
		t.Run(test.name, func(t *testing.T) {
			requireServiceCall(t, test.name, test.call)
		})
	}
}

func TestTradeServiceRequests(t *testing.T) {
	client := newServiceTestClient(t)
	ctx := context.Background()
	calls := []struct {
		name string
		call func() error
	}{
		{
			name: "PlaceOrder",
			call: func() error {
				_, err := client.Trade.PlaceOrder(ctx, &PlaceOrderRequest{
					Category: CategoryLinear, Symbol: "BTCUSDT", Side: OrderSideBuy, OrderType: OrderTypeLimit, Qty: "1", Price: "1",
					MarketUnit: "baseCoin", SlippageToleranceType: "TickSize", SlippageTolerance: "1", TriggerDirection: 1, OrderFilter: "Order",
					TriggerPrice: "1", TriggerBy: "LastPrice", TimeInForce: TimeInForcePostOnly, OrderLinkID: "order-link", ReduceOnly: true,
					CloseOnTrigger: true, TakeProfit: "2", StopLoss: "0.5", TpTriggerBy: "MarkPrice", SlTriggerBy: "IndexPrice",
					SmpType: "CancelMaker", TpSlMode: TpSlModePartial, TpLimitPrice: "2.1", SlLimitPrice: "0.4", TpOrderType: OrderTypeLimit,
					SlOrderType: OrderTypeLimit, PositionIdx: 1,
				})
				return err
			},
		},
		{
			name: "AmendOrder",
			call: func() error {
				_, err := client.Trade.AmendOrder(ctx, &AmendOrderRequest{Category: CategoryLinear, Symbol: "BTCUSDT", OrderID: "order", OrderLinkID: "order-link", Qty: "2", Price: "2", TakeProfit: "3", StopLoss: "1", TpTriggerBy: "MarkPrice", SlTriggerBy: "IndexPrice"})
				return err
			},
		},
		{
			name: "CancelOrder",
			call: func() error {
				_, err := client.Trade.CancelOrder(ctx, &CancelOrderRequest{Category: CategoryLinear, Symbol: "BTCUSDT", OrderID: "order", OrderLinkID: "order-link", OrderFilter: "Order"})
				return err
			},
		},
		{
			name: "GetOpenOrders",
			call: func() error {
				_, err := client.Trade.GetOpenOrders(ctx, &GetOpenOrdersRequest{Category: CategoryLinear, Symbol: "BTCUSDT", BaseCoin: "BTC", SettleCoin: "USDT", OrderID: "order", OrderLinkID: "order-link", OrderFilter: "Order", OpenOnly: 1, Limit: 1, Cursor: "cursor"})
				return err
			},
		},
		{
			name: "CancelAllOrders",
			call: func() error {
				_, err := client.Trade.CancelAllOrders(ctx, &CancelAllOrdersRequest{Category: CategoryLinear, Symbol: "BTCUSDT", BaseCoin: "BTC", SettleCoin: "USDT", OrderFilter: "Order", StopOrderType: "Stop"})
				return err
			},
		},
		{
			name: "GetOrderHistory",
			call: func() error {
				_, err := client.Trade.GetOrderHistory(ctx, &GetOrderHistoryRequest{Category: CategoryLinear, Symbol: "BTCUSDT", BaseCoin: "BTC", OrderID: "order", OrderLinkID: "order-link", OrderFilter: "Order", OrderStatus: OrderStatusFilled, StartTime: 1, EndTime: 2, Limit: 1, Cursor: "cursor"})
				return err
			},
		},
		{
			name: "GetTradeHistory",
			call: func() error {
				_, err := client.Trade.GetTradeHistory(ctx, &GetTradeHistoryRequest{Category: CategoryLinear, Symbol: "BTCUSDT", OrderID: "order", OrderLinkID: "order-link", BaseCoin: "BTC", StartTime: 1, EndTime: 2, ExecType: "Trade", Limit: 1, Cursor: "cursor"})
				return err
			},
		},
	}

	for _, test := range calls {
		t.Run(test.name, func(t *testing.T) {
			requireServiceCall(t, test.name, test.call)
		})
	}
}

func TestPositionServiceRequests(t *testing.T) {
	client := newServiceTestClient(t)
	ctx := context.Background()
	calls := []struct {
		name string
		call func() error
	}{
		{
			name: "GetPositionInfo",
			call: func() error {
				_, err := client.Position.GetPositionInfo(ctx, &GetPositionInfoRequest{Category: CategoryLinear, Symbol: "BTCUSDT", BaseCoin: "BTC", SettleCoin: "USDT", Limit: 1, Cursor: "cursor"})
				return err
			},
		},
		{
			name: "SetLeverage",
			call: func() error {
				_, err := client.Position.SetLeverage(ctx, &SetLeverageRequest{Category: CategoryLinear, Symbol: "BTCUSDT", BuyLeverage: "2", SellLeverage: "2"})
				return err
			},
		},
		{
			name: "SwitchIsolated",
			call: func() error {
				_, err := client.Position.SwitchIsolated(ctx, &SwitchIsolatedRequest{Category: CategoryLinear, Symbol: "BTCUSDT", TradeMode: MarginModeIsolated, BuyLeverage: "2", SellLeverage: "2"})
				return err
			},
		},
		{
			name: "SetMarginMode",
			call: func() error {
				_, err := client.Position.SetMarginMode(ctx, &SetMarginModeRequest{SetMarginMode: MarginModeCross})
				return err
			},
		},
		{
			name: "SetTradingStop",
			call: func() error {
				_, err := client.Position.SetTradingStop(ctx, &SetTradingStopRequest{Category: CategoryLinear, Symbol: "BTCUSDT", TakeProfit: "2", StopLoss: "1", TrailingStop: "1", TpTriggerBy: "MarkPrice", SlTriggerBy: "IndexPrice", ActivePrice: "1.5", TpSlMode: TpSlModePartial, TpSize: "1", SlSize: "1", TpLimitPrice: "2.1", SlLimitPrice: "0.9", TpOrderType: "Limit", SlOrderType: "Limit", PositionIdx: 1})
				return err
			},
		},
		{
			name: "ConfirmNewRiskLimit",
			call: func() error {
				_, err := client.Position.ConfirmNewRiskLimit(ctx, &ConfirmNewRiskLimitRequest{Category: CategoryLinear, Symbol: "BTCUSDT"})
				return err
			},
		},
	}

	for _, test := range calls {
		t.Run(test.name, func(t *testing.T) {
			requireServiceCall(t, test.name, test.call)
		})
	}

	if _, err := client.Position.SetRiskLimit(ctx, &SetRiskLimitRequest{Category: CategoryLinear, Symbol: "BTCUSDT", RiskID: 1}); err == nil {
		t.Fatal("SetRiskLimit() error = nil, want unsupported-operation error")
	}
}
