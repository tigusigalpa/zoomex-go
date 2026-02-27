package zoomex

import (
	"testing"
)

func TestNewClient(t *testing.T) {
	client := NewClient()
	
	if client == nil {
		t.Fatal("Expected client to be created")
	}
	
	if client.baseURL != MainnetBaseURL {
		t.Errorf("Expected baseURL to be %s, got %s", MainnetBaseURL, client.baseURL)
	}
	
	if client.recvWindow != DefaultRecvWindow {
		t.Errorf("Expected recvWindow to be %d, got %d", DefaultRecvWindow, client.recvWindow)
	}
}

func TestNewClientWithOptions(t *testing.T) {
	apiKey := "test-api-key"
	secretKey := "test-secret-key"
	
	client := NewClient(
		WithTestnet(true),
		WithAPIKey(apiKey),
		WithSecretKey(secretKey),
		WithRecvWindow(10000),
	)
	
	if client.baseURL != TestnetBaseURL {
		t.Errorf("Expected baseURL to be %s, got %s", TestnetBaseURL, client.baseURL)
	}
	
	if client.apiKey != apiKey {
		t.Errorf("Expected apiKey to be %s, got %s", apiKey, client.apiKey)
	}
	
	if client.secretKey != secretKey {
		t.Errorf("Expected secretKey to be %s, got %s", secretKey, client.secretKey)
	}
	
	if client.recvWindow != 10000 {
		t.Errorf("Expected recvWindow to be 10000, got %d", client.recvWindow)
	}
}

func TestGenerateSignature(t *testing.T) {
	client := NewClient(
		WithAPIKey("test-api-key"),
		WithSecretKey("test-secret-key"),
	)
	
	timestamp := int64(1234567890000)
	queryString := "symbol=BTCUSDT&side=Buy"
	
	signature := client.generateSignature(timestamp, queryString)
	
	if signature == "" {
		t.Error("Expected signature to be generated")
	}
	
	if len(signature) != 64 {
		t.Errorf("Expected signature length to be 64, got %d", len(signature))
	}
}

func TestClientServices(t *testing.T) {
	client := NewClient()
	
	if client.Market == nil {
		t.Error("Expected Market service to be initialized")
	}
	
	if client.Trade == nil {
		t.Error("Expected Trade service to be initialized")
	}
	
	if client.Position == nil {
		t.Error("Expected Position service to be initialized")
	}
	
	if client.Account == nil {
		t.Error("Expected Account service to be initialized")
	}
	
	if client.Asset == nil {
		t.Error("Expected Asset service to be initialized")
	}
}
