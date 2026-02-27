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

	fmt.Println("=== Get Position Info ===")
	positions, err := client.Position.GetPositionInfo(ctx, &zoomex.GetPositionInfoRequest{
		Category: zoomex.CategoryLinear,
		Symbol:   "BTCUSDT",
	})
	if err != nil {
		log.Fatalf("Failed to get position info: %v", err)
	}

	fmt.Printf("Found %d positions\n", len(positions.List))
	for i, pos := range positions.List {
		fmt.Printf("\n  Position %d:\n", i+1)
		fmt.Printf("    Symbol: %s\n", pos.Symbol)
		fmt.Printf("    Side: %s\n", pos.Side)
		fmt.Printf("    Size: %s\n", pos.Size)
		fmt.Printf("    Entry Price: %s\n", pos.AvgPrice)
		fmt.Printf("    Mark Price: %s\n", pos.MarkPrice)
		fmt.Printf("    Leverage: %s\n", pos.Leverage)
		fmt.Printf("    Unrealised PnL: %s\n", pos.UnrealisedPnl)
		fmt.Printf("    Cumulative Realised PnL: %s\n", pos.CumRealisedPnl)
		fmt.Printf("    Liquidation Price: %s\n", pos.LiqPrice)
	}

	fmt.Println("\n=== Set Leverage ===")
	leverageResp, err := client.Position.SetLeverage(ctx, &zoomex.SetLeverageRequest{
		Category:     zoomex.CategoryLinear,
		Symbol:       "BTCUSDT",
		BuyLeverage:  "10",
		SellLeverage: "10",
	})
	if err != nil {
		log.Fatalf("Failed to set leverage: %v", err)
	}
	fmt.Printf("Leverage set successfully!\n")
	fmt.Printf("  Symbol: %s\n", leverageResp.Symbol)
	fmt.Printf("  Buy Leverage: %s\n", leverageResp.BuyLeverage)
	fmt.Printf("  Sell Leverage: %s\n", leverageResp.SellLeverage)

	fmt.Println("\n=== Set Trading Stop ===")
	tradingStopResp, err := client.Position.SetTradingStop(ctx, &zoomex.SetTradingStopRequest{
		Category:   zoomex.CategoryLinear,
		Symbol:     "BTCUSDT",
		TakeProfit: "50000",
		StopLoss:   "25000",
		TpSlMode:   zoomex.TpSlModeFull,
	})
	if err != nil {
		log.Fatalf("Failed to set trading stop: %v", err)
	}
	fmt.Printf("Trading stop set successfully!\n")
	fmt.Printf("  Symbol: %s\n", tradingStopResp.Symbol)

	fmt.Println("\n=== Switch to Isolated Margin ===")
	isolatedResp, err := client.Position.SwitchIsolated(ctx, &zoomex.SwitchIsolatedRequest{
		Category:     zoomex.CategoryLinear,
		Symbol:       "BTCUSDT",
		TradeMode:    zoomex.MarginModeIsolated,
		BuyLeverage:  "10",
		SellLeverage: "10",
	})
	if err != nil {
		log.Fatalf("Failed to switch to isolated margin: %v", err)
	}
	fmt.Printf("Switched to isolated margin successfully!\n")
	fmt.Printf("  Symbol: %s\n", isolatedResp.Symbol)
}
