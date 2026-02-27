package main

import (
	"context"
	"fmt"
	"log"

	"github.com/tigusigalpa/zoomex-go"
)

func main() {
	client := zoomex.NewClient(
		zoomex.WithTestnet(true),
	)

	ctx := context.Background()

	serverTime, err := client.Market.GetServerTime(ctx)
	if err != nil {
		log.Fatalf("Failed to get server time: %v", err)
	}
	fmt.Printf("Server Time: %s (nano: %s)\n", serverTime.TimeSecond, serverTime.TimeNano)

	tickers, err := client.Market.GetTickers(ctx, &zoomex.GetTickersRequest{
		Category: zoomex.CategoryLinear,
		Symbol:   "BTCUSDT",
	})
	if err != nil {
		log.Fatalf("Failed to get tickers: %v", err)
	}

	if len(tickers.List) > 0 {
		ticker := tickers.List[0]
		fmt.Printf("\nBTC/USDT Ticker:\n")
		fmt.Printf("  Symbol: %s\n", ticker.Symbol)
		fmt.Printf("  Last Price: %s\n", ticker.LastPrice)
		fmt.Printf("  24h High: %s\n", ticker.HighPrice24h)
		fmt.Printf("  24h Low: %s\n", ticker.LowPrice24h)
		fmt.Printf("  24h Volume: %s\n", ticker.Volume24h)
		fmt.Printf("  24h Change: %s%%\n", ticker.Price24hPcnt)
	}

	klines, err := client.Market.GetKline(ctx, &zoomex.GetKlineRequest{
		Category: zoomex.CategoryLinear,
		Symbol:   "BTCUSDT",
		Interval: zoomex.Interval1h,
		Limit:    5,
	})
	if err != nil {
		log.Fatalf("Failed to get klines: %v", err)
	}

	fmt.Printf("\nRecent 1h Klines for BTC/USDT:\n")
	for i, kline := range klines.List {
		if len(kline) >= 5 {
			fmt.Printf("  %d. Open: %s, High: %s, Low: %s, Close: %s, Volume: %s\n",
				i+1, kline[1], kline[2], kline[3], kline[4], kline[5])
		}
	}

	instruments, err := client.Market.GetInstrumentsInfo(ctx, &zoomex.GetInstrumentsInfoRequest{
		Category: zoomex.CategoryLinear,
		Symbol:   "BTCUSDT",
	})
	if err != nil {
		log.Fatalf("Failed to get instruments info: %v", err)
	}

	if len(instruments.List) > 0 {
		instrument := instruments.List[0]
		fmt.Printf("\nBTC/USDT Instrument Info:\n")
		fmt.Printf("  Symbol: %s\n", instrument.Symbol)
		fmt.Printf("  Status: %s\n", instrument.Status)
		fmt.Printf("  Base Coin: %s\n", instrument.BaseCoin)
		fmt.Printf("  Quote Coin: %s\n", instrument.QuoteCoin)
		fmt.Printf("  Min Leverage: %s\n", instrument.LeverageFilter.MinLeverage)
		fmt.Printf("  Max Leverage: %s\n", instrument.LeverageFilter.MaxLeverage)
	}

	orderbook, err := client.Market.GetOrderbook(ctx, &zoomex.GetOrderbookRequest{
		Category: zoomex.CategoryLinear,
		Symbol:   "BTCUSDT",
		Limit:    5,
	})
	if err != nil {
		log.Fatalf("Failed to get orderbook: %v", err)
	}

	fmt.Printf("\nOrderbook for BTC/USDT:\n")
	fmt.Printf("  Top 5 Asks:\n")
	for i, ask := range orderbook.Asks {
		if i >= 5 {
			break
		}
		if len(ask) >= 2 {
			fmt.Printf("    %d. Price: %s, Size: %s\n", i+1, ask[0], ask[1])
		}
	}
	fmt.Printf("  Top 5 Bids:\n")
	for i, bid := range orderbook.Bids {
		if i >= 5 {
			break
		}
		if len(bid) >= 2 {
			fmt.Printf("    %d. Price: %s, Size: %s\n", i+1, bid[0], bid[1])
		}
	}
}
