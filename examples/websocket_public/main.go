package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"

	"github.com/tigusigalpa/zoomex-go"
)

func main() {
	ws := zoomex.NewWebSocket(
		zoomex.WithTestnet(true),
	)

	err := ws.SubscribeOrderbookWithCategory(zoomex.CategoryLinear, "BTCUSDT", func(data *zoomex.OrderbookData) {
		fmt.Printf("\n=== Orderbook Update ===\n")
		fmt.Printf("Symbol: %s\n", data.Symbol)
		fmt.Printf("Update ID: %d\n", data.UpdateID)
		fmt.Printf("Sequence: %d\n", data.Seq)

		fmt.Printf("\nTop 5 Asks:\n")
		for i, ask := range data.Asks {
			if i >= 5 {
				break
			}
			if len(ask) >= 2 {
				fmt.Printf("  %d. Price: %s, Size: %s\n", i+1, ask[0], ask[1])
			}
		}

		fmt.Printf("\nTop 5 Bids:\n")
		for i, bid := range data.Bids {
			if i >= 5 {
				break
			}
			if len(bid) >= 2 {
				fmt.Printf("  %d. Price: %s, Size: %s\n", i+1, bid[0], bid[1])
			}
		}
	})

	if err != nil {
		log.Fatalf("Failed to subscribe to orderbook: %v", err)
	}

	fmt.Println("Subscribed to BTC/USDT orderbook. Press Ctrl+C to exit...")

	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt)

	<-interrupt
	fmt.Println("\nClosing WebSocket connection...")
	if err := ws.Close(); err != nil {
		log.Printf("Error closing WebSocket: %v", err)
	}
}
