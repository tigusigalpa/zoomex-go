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

	fmt.Println("=== Get Wallet Balance ===")
	balance, err := client.Account.GetWalletBalance(ctx, &zoomex.GetWalletBalanceRequest{
		AccountType: zoomex.AccountTypeContract,
	})
	if err != nil {
		log.Fatalf("Failed to get wallet balance: %v", err)
	}

	for i, wallet := range balance.List {
		fmt.Printf("\nWallet %d:\n", i+1)
		fmt.Printf("  Account Type: %s\n", wallet.AccountType)
		fmt.Printf("  Total Equity: %s\n", wallet.TotalEquity)
		fmt.Printf("  Total Wallet Balance: %s\n", wallet.TotalWalletBalance)
		fmt.Printf("  Total Available Balance: %s\n", wallet.TotalAvailableBalance)
		fmt.Printf("  Total Unrealised PnL: %s\n", wallet.TotalPerpUPL)
		fmt.Printf("  Total Initial Margin: %s\n", wallet.TotalInitialMargin)
		fmt.Printf("  Total Maintenance Margin: %s\n", wallet.TotalMaintenanceMargin)

		fmt.Printf("\n  Coin Balances:\n")
		for j, coin := range wallet.Coin {
			fmt.Printf("    %d. %s:\n", j+1, coin.Coin)
			fmt.Printf("       Wallet Balance: %s\n", coin.WalletBalance)
			fmt.Printf("       Available to Withdraw: %s\n", coin.AvailableToWithdraw)
			fmt.Printf("       Equity: %s\n", coin.Equity)
			fmt.Printf("       Unrealised PnL: %s\n", coin.UnrealisedPnl)
			fmt.Printf("       Cumulative Realised PnL: %s\n", coin.CumRealisedPnl)
		}
	}

	fmt.Println("\n=== Get Upgrade Status ===")
	upgradeStatus, err := client.Account.GetUpgradeStatus(ctx)
	if err != nil {
		log.Fatalf("Failed to get upgrade status: %v", err)
	}
	fmt.Printf("Unified Update Status: %s\n", upgradeStatus.UnifiedUpdateStatus.Status)
}
