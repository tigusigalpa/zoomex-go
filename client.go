package zoomex

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"
)

const (
	MainnetBaseURL  = "https://openapi.zoomex.com"
	TestnetBaseURL  = "https://openapi-testnet.zoomex.com"
	DefaultRecvWindow = 5000
)

type Client struct {
	apiKey     string
	secretKey  string
	baseURL    string
	httpClient *http.Client
	recvWindow int64

	Market   *MarketService
	Trade    *TradeService
	Position *PositionService
	Account  *AccountService
	Asset    *AssetService
}

type ClientOption func(*Client)

func WithTestnet(testnet bool) ClientOption {
	return func(c *Client) {
		if testnet {
			c.baseURL = TestnetBaseURL
		} else {
			c.baseURL = MainnetBaseURL
		}
	}
}

func WithAPIKey(apiKey string) ClientOption {
	return func(c *Client) {
		c.apiKey = apiKey
	}
}

func WithSecretKey(secretKey string) ClientOption {
	return func(c *Client) {
		c.secretKey = secretKey
	}
}

func WithBaseURL(baseURL string) ClientOption {
	return func(c *Client) {
		c.baseURL = baseURL
	}
}

func WithHTTPClient(httpClient *http.Client) ClientOption {
	return func(c *Client) {
		c.httpClient = httpClient
	}
}

func WithRecvWindow(recvWindow int64) ClientOption {
	return func(c *Client) {
		c.recvWindow = recvWindow
	}
}

func NewClient(options ...ClientOption) *Client {
	client := &Client{
		baseURL:    MainnetBaseURL,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		recvWindow: DefaultRecvWindow,
	}

	for _, option := range options {
		option(client)
	}

	client.Market = &MarketService{client: client}
	client.Trade = &TradeService{client: client}
	client.Position = &PositionService{client: client}
	client.Account = &AccountService{client: client}
	client.Asset = &AssetService{client: client}

	return client
}

type Response struct {
	RetCode    int             `json:"retCode"`
	RetMsg     string          `json:"retMsg"`
	Result     json.RawMessage `json:"result"`
	RetExtInfo json.RawMessage `json:"retExtInfo"`
	Time       int64           `json:"time"`
}

func (c *Client) generateSignature(timestamp int64, queryString string) string {
	message := fmt.Sprintf("%d%s%d%s", timestamp, c.apiKey, c.recvWindow, queryString)
	h := hmac.New(sha256.New, []byte(c.secretKey))
	h.Write([]byte(message))
	return hex.EncodeToString(h.Sum(nil))
}

func (c *Client) doRequest(ctx context.Context, method, endpoint string, params map[string]interface{}, authenticated bool) (*Response, error) {
	url := c.baseURL + endpoint
	var body io.Reader
	var queryString string

	if method == http.MethodGet && params != nil {
		query := ""
		for k, v := range params {
			if query != "" {
				query += "&"
			}
			query += fmt.Sprintf("%s=%v", k, v)
		}
		if query != "" {
			url += "?" + query
			queryString = query
		}
	} else if method == http.MethodPost && params != nil {
		jsonBody, err := json.Marshal(params)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		body = bytes.NewReader(jsonBody)
		queryString = string(jsonBody)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	if authenticated {
		timestamp := time.Now().UnixMilli()
		signature := c.generateSignature(timestamp, queryString)

		req.Header.Set("X-BAPI-API-KEY", c.apiKey)
		req.Header.Set("X-BAPI-SIGN", signature)
		req.Header.Set("X-BAPI-SIGN-TYPE", "2")
		req.Header.Set("X-BAPI-TIMESTAMP", strconv.FormatInt(timestamp, 10))
		req.Header.Set("X-BAPI-RECV-WINDOW", strconv.FormatInt(c.recvWindow, 10))
	}

	if method == http.MethodPost {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var apiResp Response
	if err := json.Unmarshal(respBody, &apiResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if apiResp.RetCode != 0 {
		return &apiResp, fmt.Errorf("API error: code=%d, msg=%s", apiResp.RetCode, apiResp.RetMsg)
	}

	return &apiResp, nil
}
