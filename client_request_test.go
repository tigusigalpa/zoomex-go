package zoomex

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

func TestDoRequestEncodesAndSignsGETQuery(t *testing.T) {
	const (
		apiKey    = "test-api-key"
		secretKey = "test-secret-key"
	)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got, want := r.URL.RawQuery, "cursor=a%2Bb%2F%3D&symbol=BTCUSDT"; got != want {
			t.Errorf("query = %q, want %q", got, want)
		}
		timestamp, err := strconv.ParseInt(r.Header.Get("X-BAPI-TIMESTAMP"), 10, 64)
		if err != nil {
			t.Errorf("invalid timestamp: %v", err)
		}
		message := strconv.FormatInt(timestamp, 10) + apiKey + "10000" + r.URL.RawQuery
		mac := hmac.New(sha256.New, []byte(secretKey))
		_, _ = mac.Write([]byte(message))
		wantSignature := hex.EncodeToString(mac.Sum(nil))
		if got := r.Header.Get("X-BAPI-SIGN"); got != wantSignature {
			t.Errorf("signature = %q, want %q", got, wantSignature)
		}
		if got := r.Header.Get("X-BAPI-RECV-WINDOW"); got != "10000" {
			t.Errorf("recv window = %q, want 10000", got)
		}
		_, _ = w.Write([]byte(`{"retCode":0,"retMsg":"OK","result":{},"retExtInfo":{},"time":1}`))
	}))
	defer server.Close()

	client := NewClient(
		WithBaseURL(server.URL+"/"),
		WithHTTPClient(server.Client()),
		WithAPIKey(apiKey),
		WithSecretKey(secretKey),
		WithRecvWindow(10000),
	)
	if _, err := client.doRequest(context.Background(), http.MethodGet, "/orders", map[string]interface{}{
		"symbol": "BTCUSDT",
		"cursor": "a+b/=",
	}, true); err != nil {
		t.Fatalf("doRequest() error = %v", err)
	}
}

func TestDoRequestReturnsStructuredAPIErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"retCode":10006,"retMsg":"Too many visits","result":{},"retExtInfo":{},"time":1}`))
	}))
	defer server.Close()

	client := NewClient(WithBaseURL(server.URL), WithHTTPClient(server.Client()))
	_, err := client.doRequest(context.Background(), http.MethodGet, "/rate-limited", nil, false)
	if err == nil {
		t.Fatal("doRequest() error = nil, want APIError")
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error type = %T, want *APIError", err)
	}
	if apiErr.StatusCode != http.StatusTooManyRequests || apiErr.RetCode != 10006 {
		t.Errorf("APIError = %#v, want HTTP 429 / retCode 10006", apiErr)
	}
}

func TestNewClientRestoresDefaultHTTPClient(t *testing.T) {
	client := NewClient(WithHTTPClient(nil), WithRecvWindow(0))
	if client.httpClient == nil {
		t.Fatal("http client is nil")
	}
	if client.recvWindow != DefaultRecvWindow {
		t.Errorf("recvWindow = %d, want %d", client.recvWindow, DefaultRecvWindow)
	}
}

func TestMarketServiceUsesDocumentedV3Routes(t *testing.T) {
	paths := make(chan string, 10)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths <- r.URL.Path
		_, _ = w.Write([]byte(`{"retCode":0,"retMsg":"OK","result":{},"retExtInfo":{},"time":1}`))
	}))
	defer server.Close()

	client := NewClient(WithBaseURL(server.URL), WithHTTPClient(server.Client()))
	ctx := context.Background()
	calls := []func() error{
		func() error { _, err := client.Market.GetServerTime(ctx); return err },
		func() error {
			_, err := client.Market.GetKline(ctx, &GetKlineRequest{Category: CategoryLinear, Symbol: "BTCUSDT", Interval: Interval1m})
			return err
		},
		func() error {
			_, err := client.Market.GetMarkPriceKline(ctx, &GetKlineRequest{Category: CategoryLinear, Symbol: "BTCUSDT", Interval: Interval1m})
			return err
		},
		func() error {
			_, err := client.Market.GetIndexPriceKline(ctx, &GetKlineRequest{Category: CategoryLinear, Symbol: "BTCUSDT", Interval: Interval1m})
			return err
		},
		func() error {
			_, err := client.Market.GetPremiumIndexPriceKline(ctx, &GetKlineRequest{Category: CategoryLinear, Symbol: "BTCUSDT", Interval: Interval1m})
			return err
		},
		func() error {
			_, err := client.Market.GetInstrumentsInfo(ctx, &GetInstrumentsInfoRequest{Category: CategoryLinear})
			return err
		},
		func() error {
			_, err := client.Market.GetOrderbook(ctx, &GetOrderbookRequest{Category: CategoryLinear, Symbol: "BTCUSDT"})
			return err
		},
		func() error {
			_, err := client.Market.GetTickers(ctx, &GetTickersRequest{Category: CategoryLinear})
			return err
		},
		func() error {
			_, err := client.Market.GetFundingRateHistory(ctx, &GetFundingRateHistoryRequest{Category: CategoryLinear, Symbol: "BTCUSDT"})
			return err
		},
		func() error {
			_, err := client.Market.GetPublicTradingHistory(ctx, &GetPublicTradingHistoryRequest{Category: CategoryLinear, Symbol: "BTCUSDT"})
			return err
		},
	}

	for _, call := range calls {
		if err := call(); err != nil {
			t.Fatalf("market request failed: %v", err)
		}
	}

	want := []string{
		"/cloud/trade/v3/market/time",
		"/cloud/trade/v3/market/kline",
		"/cloud/trade/v3/market/mark-price-kline",
		"/cloud/trade/v3/market/index-price-kline",
		"/cloud/trade/v3/market/premium-index-price-kline",
		"/cloud/trade/v3/market/instruments-info",
		"/cloud/trade/v3/market/orderbook",
		"/cloud/trade/v3/market/tickers",
		"/cloud/trade/v3/market/funding/history",
		"/cloud/trade/v3/market/recent-trade",
	}
	for i, expected := range want {
		if got := <-paths; got != expected {
			t.Errorf("request %d path = %q, want %q", i, got, expected)
		}
	}
}

func TestWebSocketUsesV5PublicURLs(t *testing.T) {
	ws := NewWebSocket()
	if got, _ := ws.publicWebSocketURL(CategoryLinear); got != MainnetPublicWebSocketLinearURL {
		t.Errorf("linear URL = %q, want %q", got, MainnetPublicWebSocketLinearURL)
	}
	if got, _ := ws.publicWebSocketURL(CategorySpot); got != MainnetPublicWebSocketSpotURL {
		t.Errorf("spot URL = %q, want %q", got, MainnetPublicWebSocketSpotURL)
	}
	if _, err := ws.publicWebSocketURL(CategoryOption); err == nil {
		t.Error("option URL error = nil, want error")
	}

	testnetWS := NewWebSocket(WithTestnet(true))
	if got, _ := testnetWS.publicWebSocketURL(CategoryInverse); got != TestnetPublicWebSocketInverseURL {
		t.Errorf("testnet inverse URL = %q, want %q", got, TestnetPublicWebSocketInverseURL)
	}
}
