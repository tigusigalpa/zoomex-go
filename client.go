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
	"net/url"
	"strconv"
	"strings"
	"time"
)

// MainnetBaseURL, TestnetBaseURL, and DefaultRecvWindow configure default
// client connectivity and request timing.
const (
	MainnetBaseURL    = "https://openapi.zoomex.com"
	TestnetBaseURL    = "https://openapi-testnet.zoomex.com"
	DefaultRecvWindow = 5000
)

// Client provides access to Zoomex REST API services.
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

// ClientOption configures a Client created by NewClient.
type ClientOption func(*Client)

// WithTestnet selects the Zoomex testnet or mainnet REST endpoint.
func WithTestnet(testnet bool) ClientOption {
	return func(c *Client) {
		if testnet {
			c.baseURL = TestnetBaseURL
		} else {
			c.baseURL = MainnetBaseURL
		}
	}
}

// WithAPIKey sets the API key used for authenticated requests.
func WithAPIKey(apiKey string) ClientOption {
	return func(c *Client) {
		c.apiKey = apiKey
	}
}

// WithSecretKey sets the secret key used to sign authenticated requests.
func WithSecretKey(secretKey string) ClientOption {
	return func(c *Client) {
		c.secretKey = secretKey
	}
}

// WithBaseURL overrides the REST API base URL.
func WithBaseURL(baseURL string) ClientOption {
	return func(c *Client) {
		c.baseURL = strings.TrimRight(baseURL, "/")
	}
}

// WithHTTPClient sets the HTTP client used to make REST requests.
func WithHTTPClient(httpClient *http.Client) ClientOption {
	return func(c *Client) {
		c.httpClient = httpClient
	}
}

// WithRecvWindow sets the receive window, in milliseconds, for authenticated requests.
func WithRecvWindow(recvWindow int64) ClientOption {
	return func(c *Client) {
		if recvWindow > 0 {
			c.recvWindow = recvWindow
		}
	}
}

// NewClient creates a Client with the supplied options and initialized services.
func NewClient(options ...ClientOption) *Client {
	client := &Client{
		baseURL:    MainnetBaseURL,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		recvWindow: DefaultRecvWindow,
	}

	for _, option := range options {
		option(client)
	}
	if client.httpClient == nil {
		client.httpClient = &http.Client{Timeout: 30 * time.Second}
	}

	client.Market = &MarketService{client: client}
	client.Trade = &TradeService{client: client}
	client.Position = &PositionService{client: client}
	client.Account = &AccountService{client: client}
	client.Asset = &AssetService{client: client}

	return client
}

// Response is the common envelope returned by the Zoomex REST API.
type Response struct {
	RetCode    int             `json:"retCode"`
	RetMsg     string          `json:"retMsg"`
	Result     json.RawMessage `json:"result"`
	RetExtInfo json.RawMessage `json:"retExtInfo"`
	Time       int64           `json:"time"`
}

// APIError is returned when Zoomex rejects a request or the HTTP transport
// reports a non-success status. It lets callers make decisions using RetCode
// instead of parsing an error string.
type APIError struct {
	StatusCode int
	RetCode    int
	RetMsg     string
	Body       string
}

func (e *APIError) Error() string {
	if e.RetCode != 0 {
		return fmt.Sprintf("zoomex API error: code=%d, msg=%s", e.RetCode, e.RetMsg)
	}
	if e.Body != "" {
		return fmt.Sprintf("zoomex HTTP error: status=%d, body=%s", e.StatusCode, e.Body)
	}
	return fmt.Sprintf("zoomex HTTP error: status=%d", e.StatusCode)
}

func (c *Client) generateSignature(timestamp int64, queryString string) string {
	message := fmt.Sprintf("%d%s%d%s", timestamp, c.apiKey, c.recvWindow, queryString)
	h := hmac.New(sha256.New, []byte(c.secretKey))
	h.Write([]byte(message))
	return hex.EncodeToString(h.Sum(nil))
}

func (c *Client) doRequest(ctx context.Context, method, endpoint string, params map[string]interface{}, authenticated bool) (*Response, error) {
	requestURL := c.baseURL + endpoint
	var body io.Reader
	var queryString string

	switch method {
	case http.MethodGet:
		if params != nil {
			query := url.Values{}
			for key, value := range params {
				switch value := value.(type) {
				case []string:
					for _, item := range value {
						query.Add(key, item)
					}
				default:
					query.Set(key, fmt.Sprint(value))
				}
			}
			queryString = query.Encode()
			if queryString != "" {
				requestURL += "?" + queryString
			}
		}
	case http.MethodPost:
		if params == nil {
			params = map[string]interface{}{}
		}
		jsonBody, err := json.Marshal(params)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		body = bytes.NewReader(jsonBody)
		queryString = string(jsonBody)
	default:
		return nil, fmt.Errorf("unsupported HTTP method %q", method)
	}

	req, err := http.NewRequestWithContext(ctx, method, requestURL, body)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	if authenticated {
		if c.apiKey == "" || c.secretKey == "" {
			return nil, fmt.Errorf("Zoomex API key and secret key are required for authenticated endpoints")
		}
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
		if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
			return nil, &APIError{StatusCode: resp.StatusCode, Body: string(respBody)}
		}
		return nil, fmt.Errorf("failed to unmarshal Zoomex response: %w", err)
	}

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return &apiResp, &APIError{
			StatusCode: resp.StatusCode,
			RetCode:    apiResp.RetCode,
			RetMsg:     apiResp.RetMsg,
			Body:       string(respBody),
		}
	}
	if apiResp.RetCode != 0 {
		return &apiResp, &APIError{RetCode: apiResp.RetCode, RetMsg: apiResp.RetMsg}
	}

	return &apiResp, nil
}
