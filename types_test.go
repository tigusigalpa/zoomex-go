package zoomex

import (
	"testing"
)

func TestCategoryConstants(t *testing.T) {
	tests := []struct {
		name     string
		category Category
		expected string
	}{
		{"Linear", CategoryLinear, "linear"},
		{"Inverse", CategoryInverse, "inverse"},
		{"Spot", CategorySpot, "spot"},
		{"Option", CategoryOption, "option"},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.category) != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, string(tt.category))
			}
		})
	}
}

func TestOrderSideConstants(t *testing.T) {
	tests := []struct {
		name     string
		side     OrderSide
		expected string
	}{
		{"Buy", OrderSideBuy, "Buy"},
		{"Sell", OrderSideSell, "Sell"},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.side) != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, string(tt.side))
			}
		})
	}
}

func TestOrderTypeConstants(t *testing.T) {
	tests := []struct {
		name      string
		orderType OrderType
		expected  string
	}{
		{"Limit", OrderTypeLimit, "Limit"},
		{"Market", OrderTypeMarket, "Market"},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.orderType) != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, string(tt.orderType))
			}
		})
	}
}

func TestIntervalConstants(t *testing.T) {
	tests := []struct {
		name     string
		interval Interval
		expected string
	}{
		{"1 minute", Interval1m, "1"},
		{"3 minutes", Interval3m, "3"},
		{"5 minutes", Interval5m, "5"},
		{"15 minutes", Interval15m, "15"},
		{"30 minutes", Interval30m, "30"},
		{"1 hour", Interval1h, "60"},
		{"2 hours", Interval2h, "120"},
		{"4 hours", Interval4h, "240"},
		{"1 day", Interval1d, "D"},
		{"1 week", Interval1w, "W"},
		{"1 month", Interval1M, "M"},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if string(tt.interval) != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, string(tt.interval))
			}
		})
	}
}
