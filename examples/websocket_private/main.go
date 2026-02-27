package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"

	"github.com/tigusigalpa/zoomex-go"
)

func main() {
	apiKey := os.Getenv("ZOOMEX_API_KEY")
	secretKey := os.Getenv("ZOOMEX_SECRET_KEY")

	if apiKey == "" || secretKey == "" {
		log.Fatal("Please set ZOOMEX_API_KEY and ZOOMEX_SECRET_KEY environment variables")
	}

	ws := zoomex.NewWebSocket(
		zoomex.WithTestnet(true),
		zoomex.WithAPIKey(apiKey),
		zoomex.WithSecretKey(secretKey),
	)

	err := ws.SubscribeOrder(func(data *zoomex.OrderUpdateData) {
		fmt.Printf("\n=== Order Update ===\n")
		fmt.Printf("Order ID: %s\n", data.OrderID)
		fmt.Printf("Symbol: %s\n", data.Symbol)
		fmt.Printf("Side: %s\n", data.Side)
		fmt.Printf("Order Type: %s\n", data.OrderType)
		fmt.Printf("Price: %s\n", data.Price)
		fmt.Printf("Qty: %s\n", data.Qty)
		fmt.Printf("Status: %s\n", data.OrderStatus)
		fmt.Printf("Created: %s\n", data.CreatedTime)
		fmt.Printf("Updated: %s\n", data.UpdatedTime)
	})
	if err != nil {
		log.Fatalf("Failed to subscribe to orders: %v", err)
	}

	err = ws.SubscribePosition(func(data *zoomex.PositionUpdateData) {
		fmt.Printf("\n=== Position Update ===\n")
		fmt.Printf("Symbol: %s\n", data.Symbol)
		fmt.Printf("Side: %s\n", data.Side)
		fmt.Printf("Size: %s\n", data.Size)
		fmt.Printf("Entry Price: %s\n", data.EntryPrice)
		fmt.Printf("Mark Price: %s\n", data.MarkPrice)
		fmt.Printf("Unrealised PnL: %s\n", data.UnrealisedPnl)
		fmt.Printf("Cumulative Realised PnL: %s\n", data.CumRealisedPnl)
	})
	if err != nil {
		log.Fatalf("Failed to subscribe to positions: %v", err)
	}

	err = ws.SubscribeExecution(func(data *zoomex.ExecutionUpdateData) {
		fmt.Printf("\n=== Execution Update ===\n")
		fmt.Printf("Exec ID: %s\n", data.ExecID)
		fmt.Printf("Order ID: %s\n", data.OrderID)
		fmt.Printf("Symbol: %s\n", data.Symbol)
		fmt.Printf("Side: %s\n", data.Side)
		fmt.Printf("Exec Price: %s\n", data.ExecPrice)
		fmt.Printf("Exec Qty: %s\n", data.ExecQty)
		fmt.Printf("Exec Type: %s\n", data.ExecType)
		fmt.Printf("Exec Fee: %s\n", data.ExecFee)
		fmt.Printf("Is Maker: %t\n", data.IsMaker)
		fmt.Printf("Exec Time: %s\n", data.ExecTime)
	})
	if err != nil {
		log.Fatalf("Failed to subscribe to executions: %v", err)
	}

	err = ws.SubscribeWallet(func(data *zoomex.WalletUpdateData) {
		fmt.Printf("\n=== Wallet Update ===\n")
		fmt.Printf("Account Type: %s\n", data.AccountType)
		fmt.Printf("Total Equity: %s\n", data.TotalEquity)
		fmt.Printf("Total Wallet Balance: %s\n", data.TotalWalletBalance)
		fmt.Printf("Total Available Balance: %s\n", data.TotalAvailableBalance)
		fmt.Printf("Total Unrealised PnL: %s\n", data.TotalPerpUPL)

		fmt.Printf("\nCoin Balances:\n")
		for i, coin := range data.Coin {
			fmt.Printf("  %d. %s: Wallet=%s, Available=%s, Unrealised PnL=%s\n",
				i+1, coin.Coin, coin.WalletBalance, coin.AvailableToWithdraw, coin.UnrealisedPnl)
		}
	})
	if err != nil {
		log.Fatalf("Failed to subscribe to wallet: %v", err)
	}

	fmt.Println("Subscribed to private topics. Press Ctrl+C to exit...")

	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt)

	<-interrupt
	fmt.Println("\nClosing WebSocket connection...")
	if err := ws.Close(); err != nil {
		log.Printf("Error closing WebSocket: %v", err)
	}
}
