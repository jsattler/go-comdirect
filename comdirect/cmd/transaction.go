package cmd

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/jsattler/go-comdirect/pkg/comdirect"
	"github.com/spf13/cobra"
)

var (
	transactionColumns = []column[comdirect.AccountTransaction]{
		{key: "remitter", header: "REMITTER", value: remitterName, short: func(t comdirect.AccountTransaction) string { return truncate(remitterName(t), 30) }},
		{key: "creditor", header: "CREDITOR", value: func(t comdirect.AccountTransaction) string { return t.Creditor.HolderName }},
		{key: "date", header: "BOOKING DATE", value: func(t comdirect.AccountTransaction) string { return t.BookingDate }},
		{key: "status", header: "STATUS", value: func(t comdirect.AccountTransaction) string { return t.BookingStatus }},
		{key: "type", header: "TYPE", value: func(t comdirect.AccountTransaction) string { return t.TransactionType.Text }},
		{key: "amount", header: "VALUE", align: alignRight, value: func(t comdirect.AccountTransaction) string { return formatAmountValue(t.Amount) }},
		{key: "currency", header: "UNIT", value: func(t comdirect.AccountTransaction) string { return t.Amount.Unit }},
		{key: "debtor", header: "DEBTOR", wide: true, value: func(t comdirect.AccountTransaction) string { return t.Debtor.HolderName }},
		{key: "valuta-date", header: "VALUTA DATE", wide: true, value: func(t comdirect.AccountTransaction) string { return t.ValutaDate }},
		{key: "reference", header: "REFERENCE", wide: true, value: func(t comdirect.AccountTransaction) string { return t.Reference }},
		{key: "info", header: "INFO", wide: true, value: func(t comdirect.AccountTransaction) string { return t.RemittanceInfo }},
	}

	transactionCmd = &cobra.Command{
		Use:   "transaction",
		Short: "list account transactions",
		Args:  cobra.MinimumNArgs(1),
		RunE:  transaction,
	}
)

func transaction(cmd *cobra.Command, args []string) error {
	p, err := newPrinter(cmd, transactionColumns)
	if err != nil {
		return err
	}
	var since time.Time
	var pageCount int
	if sinceFlag != "" {
		since, err = time.Parse(time.DateOnly, sinceFlag)
		if err != nil {
			return usageErrorf("invalid date %q for --since: must have the form YYYY-MM-DD", sinceFlag)
		}
		pageCount, err = strconv.Atoi(countFlag)
		if err != nil || pageCount <= 0 {
			return usageErrorf("invalid page count %q: must be a positive number", countFlag)
		}
	}

	client, err := initClient(cmd)
	if err != nil {
		return err
	}
	ctx, cancel := contextWithTimeout(cmd)
	defer cancel()

	var transactions *comdirect.AccountTransactions
	if sinceFlag == "" {
		options := comdirect.NewOptions().
			Set(comdirect.PagingCountQueryKey, countFlag).
			Set(comdirect.PagingFirstQueryKey, indexFlag)
		transactions, err = client.Transactions(ctx, args[0], options)
	} else {
		transactions, err = getTransactionsSince(ctx, client, args[0], since, pageCount)
	}
	if err != nil {
		return fmt.Errorf("failed to retrieve transactions: %w", err)
	}

	return p.print(result[comdirect.AccountTransaction]{
		raw:     transactions,
		rows:    transactions.Values,
		caption: fmt.Sprintf("%d out of %d", len(transactions.Values), transactions.Paging.Matches),
	})
}

// getTransactionsSince fetches all pages of transactions and filters them by booking date.
// The API can't filter by date and doesn't guarantee a sort order, so every page is needed.
func getTransactionsSince(ctx context.Context, client *comdirect.Client, accountID string, since time.Time, pageCount int) (*comdirect.AccountTransactions, error) {
	transactions := &comdirect.AccountTransactions{}
	for {
		options := comdirect.NewOptions().
			Set(comdirect.PagingCountQueryKey, fmt.Sprint(pageCount)).
			Set(comdirect.PagingFirstQueryKey, fmt.Sprint(len(transactions.Values)))

		page, err := client.Transactions(ctx, accountID, options)
		if err != nil {
			return nil, err
		}

		transactions.Paging.Matches = page.Paging.Matches
		transactions.Values = append(transactions.Values, page.Values...)
		if len(page.Values) == 0 || len(transactions.Values) >= page.Paging.Matches {
			break
		}
	}
	return transactions.FilterSince(since)
}

func remitterName(t comdirect.AccountTransaction) string {
	if t.Remitter.HolderName == "" {
		return "N/A"
	}
	return t.Remitter.HolderName
}
