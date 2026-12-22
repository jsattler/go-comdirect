package cmd

import (
	"github.com/jsattler/go-comdirect/pkg/comdirect"
	"github.com/spf13/cobra"
)

var (
	balanceColumns = []column[comdirect.AccountBalance]{
		{key: "id", header: "ID", value: func(a comdirect.AccountBalance) string { return a.AccountId }},
		{key: "type", header: "TYPE", value: func(a comdirect.AccountBalance) string { return a.Account.AccountType.Text }},
		{key: "iban", header: "IBAN", value: func(a comdirect.AccountBalance) string { return a.Account.Iban }},
		{key: "balance", header: "BALANCE", align: alignRight, value: func(a comdirect.AccountBalance) string { return a.Balance.Value }},
		{key: "currency", header: "CURRENCY", wide: true, value: func(a comdirect.AccountBalance) string { return a.Balance.Unit }},
		{key: "available", header: "AVAILABLE", align: alignRight, wide: true, value: func(a comdirect.AccountBalance) string { return a.AvailableCashAmount.Value }},
	}

	balanceCmd = &cobra.Command{
		Use:   "balance",
		Short: "list account balances",
		RunE:  balance,
	}
)

func balance(cmd *cobra.Command, args []string) error {
	return printBalances(cmd, balanceColumns)
}
