package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/tigusigalpa/zoomex-go"
)

func main() {
	apiKey := os.Getenv("ZOOMEX_API_KEY")
	secretKey := os.Getenv("ZOOMEX_SECRET_KEY")

	if apiKey == "" || secretKey == "" {
		log.Fatal("Please set ZOOMEX_API_KEY and ZOOMEX_SECRET_KEY environment variables")
	}

	client := zoomex.NewClient(
		zoomex.WithTestnet(true),
		zoomex.WithAPIKey(apiKey),
		zoomex.WithSecretKey(secretKey),
	)

	ctx := context.Background()

	fmt.Println("=== Place Limit Order ===")
	placeResp, err := client.Trade.PlaceOrder(ctx, &zoomex.PlaceOrderRequest{
		Category:    zoomex.CategoryLinear,
		Symbol:      "BTCUSDT",
		Side:        zoomex.OrderSideBuy,
		OrderType:   zoomex.OrderTypeLimit,
		Qty:         "0.001",
		Price:       "30000",
		TimeInForce: zoomex.TimeInForceGTC,
	})
	if err != nil {
		log.Fatalf("Failed to place order: %v", err)
	}
	fmt.Printf("Order placed successfully!\n")
	fmt.Printf("  Order ID: %s\n", placeResp.OrderID)
	fmt.Printf("  Order Link ID: %s\n", placeResp.OrderLinkID)

	orderID := placeResp.OrderID

	fmt.Println("\n=== Get Open Orders ===")
	openOrders, err := client.Trade.GetOpenOrders(ctx, &zoomex.GetOpenOrdersRequest{
		Category: zoomex.CategoryLinear,
		Symbol:   "BTCUSDT",
	})
	if err != nil {
		log.Fatalf("Failed to get open orders: %v", err)
	}
	fmt.Printf("Found %d open orders\n", len(openOrders.List))
	for i, order := range openOrders.List {
		fmt.Printf("  %d. Order ID: %s, Symbol: %s, Side: %s, Price: %s, Qty: %s, Status: %s\n",
			i+1, order.OrderID, order.Symbol, order.Side, order.Price, order.Qty, order.OrderStatus)
	}

	fmt.Println("\n=== Amend Order ===")
	amendResp, err := client.Trade.AmendOrder(ctx, &zoomex.AmendOrderRequest{
		Category: zoomex.CategoryLinear,
		Symbol:   "BTCUSDT",
		OrderID:  orderID,
		Price:    "31000",
	})
	if err != nil {
		log.Fatalf("Failed to amend order: %v", err)
	}
	fmt.Printf("Order amended successfully!\n")
	fmt.Printf("  Order ID: %s\n", amendResp.OrderID)

	fmt.Println("\n=== Cancel Order ===")
	cancelResp, err := client.Trade.CancelOrder(ctx, &zoomex.CancelOrderRequest{
		Category: zoomex.CategoryLinear,
		Symbol:   "BTCUSDT",
		OrderID:  orderID,
	})
	if err != nil {
		log.Fatalf("Failed to cancel order: %v", err)
	}
	fmt.Printf("Order cancelled successfully!\n")
	fmt.Printf("  Order ID: %s\n", cancelResp.OrderID)

	fmt.Println("\n=== Get Order History ===")
	orderHistory, err := client.Trade.GetOrderHistory(ctx, &zoomex.GetOrderHistoryRequest{
		Category: zoomex.CategoryLinear,
		Symbol:   "BTCUSDT",
		Limit:    5,
	})
	if err != nil {
		log.Fatalf("Failed to get order history: %v", err)
	}
	fmt.Printf("Found %d historical orders\n", len(orderHistory.List))
	for i, order := range orderHistory.List {
		fmt.Printf("  %d. Order ID: %s, Symbol: %s, Side: %s, Price: %s, Qty: %s, Status: %s\n",
			i+1, order.OrderID, order.Symbol, order.Side, order.Price, order.Qty, order.OrderStatus)
	}

	fmt.Println("\n=== Get Trade History ===")
	tradeHistory, err := client.Trade.GetTradeHistory(ctx, &zoomex.GetTradeHistoryRequest{
		Category: zoomex.CategoryLinear,
		Symbol:   "BTCUSDT",
		Limit:    5,
	})
	if err != nil {
		log.Fatalf("Failed to get trade history: %v", err)
	}
	fmt.Printf("Found %d executions\n", len(tradeHistory.List))
	for i, exec := range tradeHistory.List {
		fmt.Printf("  %d. Exec ID: %s, Symbol: %s, Side: %s, Price: %s, Qty: %s\n",
			i+1, exec.ExecID, exec.Symbol, exec.Side, exec.ExecPrice, exec.ExecQty)
	}
}
