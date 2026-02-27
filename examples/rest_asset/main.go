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

	fmt.Println("=== Get Coin Info ===")
	coinInfo, err := client.Asset.GetCoinInfo(ctx, &zoomex.GetCoinInfoRequest{
		Coin: "USDT",
	})
	if err != nil {
		log.Fatalf("Failed to get coin info: %v", err)
	}

	for i, coin := range coinInfo.Rows {
		fmt.Printf("\nCoin %d:\n", i+1)
		fmt.Printf("  Name: %s\n", coin.Name)
		fmt.Printf("  Coin: %s\n", coin.Coin)
		fmt.Printf("  Remain Amount: %s\n", coin.RemainAmount)
		fmt.Printf("  Chains:\n")
		for j, chain := range coin.Chains {
			fmt.Printf("    %d. Chain: %s\n", j+1, chain.Chain)
			fmt.Printf("       Chain Type: %s\n", chain.ChainType)
			fmt.Printf("       Withdraw Fee: %s\n", chain.WithdrawFee)
			fmt.Printf("       Deposit Min: %s\n", chain.DepositMin)
			fmt.Printf("       Withdraw Min: %s\n", chain.WithdrawMin)
			fmt.Printf("       Chain Deposit: %s\n", chain.ChainDeposit)
			fmt.Printf("       Chain Withdraw: %s\n", chain.ChainWithdraw)
		}
	}

	fmt.Println("\n=== Get All Coins Balance ===")
	allBalance, err := client.Asset.GetAllCoinsBalance(ctx, &zoomex.GetAllCoinsBalanceRequest{
		AccountType: zoomex.AccountTypeContract,
	})
	if err != nil {
		log.Fatalf("Failed to get all coins balance: %v", err)
	}

	fmt.Printf("Account Type: %s\n", allBalance.AccountType)
	fmt.Printf("Member ID: %s\n", allBalance.MemberID)
	fmt.Printf("\nBalances:\n")
	for i, balance := range allBalance.Balance {
		fmt.Printf("  %d. %s: Wallet=%s, Available=%s\n",
			i+1, balance.Coin, balance.WalletBalance, balance.AvailableToWithdraw)
	}

	fmt.Println("\n=== Get Deposit Records ===")
	deposits, err := client.Asset.GetDepositRecords(ctx, &zoomex.GetDepositRecordsRequest{
		Limit: 5,
	})
	if err != nil {
		log.Fatalf("Failed to get deposit records: %v", err)
	}

	fmt.Printf("Found %d deposit records\n", len(deposits.Rows))
	for i, deposit := range deposits.Rows {
		fmt.Printf("  %d. Coin: %s, Amount: %s, Status: %s, TxID: %s\n",
			i+1, deposit.Coin, deposit.Amount, deposit.Status, deposit.TxID)
	}

	fmt.Println("\n=== Get Withdrawal Records ===")
	withdrawals, err := client.Asset.GetWithdrawalRecords(ctx, &zoomex.GetWithdrawalRecordsRequest{
		Limit: 5,
	})
	if err != nil {
		log.Fatalf("Failed to get withdrawal records: %v", err)
	}

	fmt.Printf("Found %d withdrawal records\n", len(withdrawals.Rows))
	for i, withdrawal := range withdrawals.Rows {
		fmt.Printf("  %d. Coin: %s, Amount: %s, Status: %s, TxID: %s\n",
			i+1, withdrawal.Coin, withdrawal.Amount, withdrawal.Status, withdrawal.TxID)
	}

	fmt.Println("\n=== Get Internal Transfer Records ===")
	transfers, err := client.Asset.GetInternalTransferRecords(ctx, &zoomex.GetInternalTransferRecordsRequest{
		Limit: 5,
	})
	if err != nil {
		log.Fatalf("Failed to get internal transfer records: %v", err)
	}

	fmt.Printf("Found %d transfer records\n", len(transfers.List))
	for i, transfer := range transfers.List {
		fmt.Printf("  %d. Transfer ID: %s, Coin: %s, Amount: %s, From: %s, To: %s, Status: %s\n",
			i+1, transfer.TransferID, transfer.Coin, transfer.Amount,
			transfer.FromAccountType, transfer.ToAccountType, transfer.Status)
	}
}
