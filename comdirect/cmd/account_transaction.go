package cmd

import (
	"context"
	"fmt"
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

	accountTransactionCmd = newNounCmd("account-transaction", "show account transactions", "account-transactions", "atx")

	accountTransactionListCmd = &cobra.Command{
		Use:   "list",
		Short: "list the transactions of an account",
		Long: `List the transactions of an account.

With --since or --until, all booked transactions in the period are listed unless --limit is set.
Transactions that are not booked yet are left out then.`,
		Args: cobra.NoArgs,
		RunE: accountTransactionList,
	}

	transactionCmd = &cobra.Command{
		Use:        "transaction",
		Short:      "list account transactions",
		Deprecated: "use 'comdirect account-transaction list --account <id>' instead",
		Args:       cobra.ExactArgs(1),
		RunE:       legacyTransaction,
	}
)

func accountTransactionList(cmd *cobra.Command, args []string) error {
	p, err := newPrinter(cmd, transactionColumns)
	if err != nil {
		return err
	}
	period, err := parsePeriod(sinceFlag, untilFlag)
	if err != nil {
		return err
	}
	limit, err := resultLimit()
	if err != nil {
		return err
	}
	if period.isSet() && !cmd.Flags().Changed("limit") {
		limit = 0
	}

	client, err := newClient(cmd)
	if err != nil {
		return err
	}
	accountID, err := resolveAccount(cmd, client)
	if err != nil {
		return err
	}
	transactions, err := fetchTransactions(cmd, client, accountID, period, limit)
	if err != nil {
		return err
	}
	return printTransactions(p, transactions)
}

func printTransactions(p *printer[comdirect.AccountTransaction], transactions *comdirect.AccountTransactions) error {
	return p.print(result[comdirect.AccountTransaction]{
		raw:     transactions,
		rows:    transactions.Values,
		caption: fmt.Sprintf("%d out of %d", len(transactions.Values), transactions.Paging.Matches),
	})
}

// fetchTransactions returns up to limit transactions, or all if limit is 0.
//
// The API only accepts paging-first together with transactionState=BOOKED, so transactions that
// are not booked yet are requested separately. It can't filter by date and doesn't guarantee a
// sort order, so a period needs all pages.
func fetchTransactions(cmd *cobra.Command, client apiClient, accountID string, period period, limit int) (*comdirect.AccountTransactions, error) {
	fetch := func(options *comdirect.Options) (*comdirect.AccountTransactions, error) {
		page, err := request(cmd, func(ctx context.Context) (*comdirect.AccountTransactions, error) {
			return client.Transactions(ctx, accountID, options)
		})
		if err != nil {
			return nil, fmt.Errorf("failed to retrieve transactions: %w", err)
		}
		return page, nil
	}

	transactions := &comdirect.AccountTransactions{Values: []comdirect.AccountTransaction{}}
	bookedLimit := limit
	if period.isSet() {
		bookedLimit = 0
	} else {
		pending, err := fetch(comdirect.NewOptions().Set(comdirect.TransactionStateQueryKey, "NOTBOOKED"))
		if err != nil {
			return nil, err
		}
		transactions.Values = append(transactions.Values, pending.Values...)
		transactions.Paging.Matches = pending.Paging.Matches
	}

	booked, matches, err := fetchPages(bookedLimit, func(first int) ([]comdirect.AccountTransaction, comdirect.Paging, error) {
		page, err := fetch(comdirect.NewOptions().
			Set(comdirect.TransactionStateQueryKey, "BOOKED").
			Set(comdirect.PagingFirstQueryKey, fmt.Sprint(first)))
		if err != nil {
			return nil, comdirect.Paging{}, err
		}
		return page.Values, page.Paging, nil
	})
	if err != nil {
		return nil, err
	}
	transactions.Paging.Matches += matches

	for _, t := range booked {
		ok, err := period.contains(t.BookingDate)
		if err != nil {
			return nil, fmt.Errorf("invalid booking date of transaction %q: %w", t.Reference, err)
		}
		if ok {
			transactions.Values = append(transactions.Values, t)
		}
	}
	if limit > 0 && len(transactions.Values) > limit {
		transactions.Values = transactions.Values[:limit]
	}
	return transactions, nil
}

// period is a range of days. Both ends are inclusive and optional.
type period struct {
	since, until time.Time
}

func parsePeriod(since, until string) (period, error) {
	var p period
	for _, f := range []struct {
		name, value string
		date        *time.Time
	}{{"since", since, &p.since}, {"until", until, &p.until}} {
		if f.value == "" {
			continue
		}
		date, err := time.Parse(time.DateOnly, f.value)
		if err != nil {
			return period{}, usageErrorf("invalid date %q for --%s: must have the form YYYY-MM-DD", f.value, f.name)
		}
		*f.date = date
	}
	if !p.since.IsZero() && !p.until.IsZero() && p.until.Before(p.since) {
		return period{}, usageErrorf("--until must not be before --since")
	}
	return p, nil
}

func (p period) isSet() bool {
	return !p.since.IsZero() || !p.until.IsZero()
}

func (p period) contains(day string) (bool, error) {
	if !p.isSet() {
		return true, nil
	}
	date, err := time.Parse(time.DateOnly, day)
	if err != nil {
		return false, err
	}
	return !date.Before(p.since) && (p.until.IsZero() || !date.After(p.until)), nil
}

// legacyTransaction supports the positional account ID and the --index and --count flags.
func legacyTransaction(cmd *cobra.Command, args []string) error {
	p, err := newPrinter(cmd, transactionColumns)
	if err != nil {
		return err
	}
	period, err := parsePeriod(sinceFlag, "")
	if err != nil {
		return err
	}
	client, err := newClient(cmd)
	if err != nil {
		return err
	}
	if period.isSet() {
		transactions, err := fetchTransactions(cmd, client, args[0], period, 0)
		if err != nil {
			return err
		}
		return printTransactions(p, transactions)
	}

	options := comdirect.NewOptions().Set(comdirect.PagingCountQueryKey, fmt.Sprint(countFlag))
	if indexFlag != 0 {
		options.Set(comdirect.PagingFirstQueryKey, fmt.Sprint(indexFlag)).
			Set(comdirect.TransactionStateQueryKey, "BOOKED")
	}
	transactions, err := request(cmd, func(ctx context.Context) (*comdirect.AccountTransactions, error) {
		return client.Transactions(ctx, args[0], options)
	})
	if err != nil {
		return fmt.Errorf("failed to retrieve transactions: %w", err)
	}
	return printTransactions(p, transactions)
}

func remitterName(t comdirect.AccountTransaction) string {
	if t.Remitter.HolderName == "" {
		return "N/A"
	}
	return t.Remitter.HolderName
}
