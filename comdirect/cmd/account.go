package cmd

import (
	"github.com/jsattler/go-comdirect/pkg/comdirect"
	"github.com/spf13/cobra"
)

var (
	accountColumns = []column[comdirect.AccountBalance]{
		{key: "id", header: "ID", value: func(a comdirect.AccountBalance) string { return a.AccountId }},
		{key: "type", header: "TYPE", value: func(a comdirect.AccountBalance) string { return a.Account.AccountType.Text }},
		{key: "iban", header: "IBAN", value: func(a comdirect.AccountBalance) string { return a.Account.Iban }},
		{key: "credit-limit", header: "CREDIT LIMIT", align: alignRight, value: func(a comdirect.AccountBalance) string { return a.Account.CreditLimit.Value }},
		{key: "display-id", header: "DISPLAY ID", wide: true, value: func(a comdirect.AccountBalance) string { return a.Account.AccountDisplayID }},
		{key: "currency", header: "CURRENCY", wide: true, value: func(a comdirect.AccountBalance) string { return a.Account.Currency }},
	}

	accountCmd = &cobra.Command{
		Use:   "account",
		Short: "list all available accounts",
		Args:  cobra.NoArgs,
		RunE:  account,
	}
)

func account(cmd *cobra.Command, args []string) error {
	return printBalances(cmd, accountColumns)
}

func printBalances(cmd *cobra.Command, columns []column[comdirect.AccountBalance]) error {
	p, err := newPrinter(cmd, columns)
	if err != nil {
		return err
	}
	client, err := initClient(cmd)
	if err != nil {
		return err
	}
	ctx, cancel := contextWithTimeout(cmd)
	defer cancel()
	balances, err := client.Balances(ctx)
	if err != nil {
		return err
	}
	return p.print(result[comdirect.AccountBalance]{raw: balances, rows: balances.Values})
}
