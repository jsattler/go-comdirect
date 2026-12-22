package cmd

import (
	"context"

	"github.com/jsattler/go-comdirect/pkg/comdirect"
	"github.com/spf13/cobra"
)

var (
	accountColumns = []column[comdirect.AccountBalance]{
		{key: "id", header: "ID", value: func(a comdirect.AccountBalance) string { return a.AccountId }},
		{key: "type", header: "TYPE", value: func(a comdirect.AccountBalance) string { return a.Account.AccountType.Text }},
		{key: "iban", header: "IBAN", value: func(a comdirect.AccountBalance) string { return a.Account.Iban }},
		{key: "balance", header: "BALANCE", align: alignRight, value: func(a comdirect.AccountBalance) string { return a.Balance.Value }},
		{key: "currency", header: "CURRENCY", value: func(a comdirect.AccountBalance) string { return a.Balance.Unit }},
		{key: "display-id", header: "DISPLAY ID", wide: true, value: func(a comdirect.AccountBalance) string { return a.Account.AccountDisplayID }},
		{key: "available", header: "AVAILABLE", align: alignRight, wide: true, value: func(a comdirect.AccountBalance) string { return a.AvailableCashAmount.Value }},
		{key: "credit-limit", header: "CREDIT LIMIT", align: alignRight, wide: true, value: func(a comdirect.AccountBalance) string { return a.Account.CreditLimit.Value }},
	}

	accountCmd = &cobra.Command{
		Use:     "account",
		Aliases: []string{"accounts", "acc"},
		Short:   "show accounts and balances",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			warnDeprecated(cmd, "comdirect account list")
			return accountList(cmd, args)
		},
	}

	accountListCmd = &cobra.Command{
		Use:   "list",
		Short: "list all accounts with their balances",
		Args:  cobra.NoArgs,
		RunE:  accountList,
	}

	accountGetCmd = &cobra.Command{
		Use:   "get",
		Short: "show an account with its balance",
		Args:  cobra.NoArgs,
		RunE:  accountGet,
	}

	balanceCmd = &cobra.Command{
		Use:        "balance",
		Short:      "list account balances",
		Deprecated: "use 'comdirect account list' instead",
		RunE:       accountList,
	}
)

func accountList(cmd *cobra.Command, args []string) error {
	p, err := newPrinter(cmd, accountColumns)
	if err != nil {
		return err
	}
	client, err := newClient(cmd)
	if err != nil {
		return err
	}
	balances, err := request(cmd, client.Balances)
	if err != nil {
		return err
	}
	return p.print(result[comdirect.AccountBalance]{raw: balances, rows: balances.Values})
}

func accountGet(cmd *cobra.Command, args []string) error {
	p, err := newPrinter(cmd, accountColumns)
	if err != nil {
		return err
	}
	client, err := newClient(cmd)
	if err != nil {
		return err
	}
	accountID, err := resolveAccount(cmd, client)
	if err != nil {
		return err
	}
	balance, err := request(cmd, func(ctx context.Context) (*comdirect.AccountBalance, error) {
		return client.Balance(ctx, accountID)
	})
	if err != nil {
		return err
	}
	return p.print(result[comdirect.AccountBalance]{raw: balance, rows: []comdirect.AccountBalance{*balance}})
}
