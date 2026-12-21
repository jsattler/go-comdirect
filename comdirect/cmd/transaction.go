package cmd

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/jsattler/go-comdirect/pkg/comdirect"
	"github.com/spf13/cobra"
)

var (
	transactionHeader = []string{"REMITTER", "CREDITOR", "BOOKING DATE", "STATUS", "TYPE", "VALUE", "UNIT"}
	transactionCmd    = &cobra.Command{
		Use:   "transaction",
		Short: "list account transactions",
		Args:  cobra.MinimumNArgs(1),
		Run:   transaction,
	}
)

func transaction(cmd *cobra.Command, args []string) {
	var transactions = &comdirect.AccountTransactions{}
	var err error
	client := initClient()
	ctx, cancel := contextWithTimeout()
	defer cancel()

	if sinceFlag == "" {
		options := comdirect.NewOptions().
			Set(comdirect.PagingCountQueryKey, countFlag).
			Set(comdirect.PagingFirstQueryKey, indexFlag)
		transactions, err = client.Transactions(ctx, args[0], options)
		if err != nil {
			log.Fatalf("Failed to retrieve transactions: %s", err)
		}
	} else {
		transactions = getTransactionsSince(sinceFlag, client, args[0])
	}

	switch formatFlag {
	case "json":
		printJSON(transactions)
	case "markdown":
		printTransactionTable(transactions)
	case "csv":
		printTransactionCSV(transactions)
	default:
		printTransactionTable(transactions)
	}
}

// getTransactionsSince fetches all pages of transactions and filters them by booking date.
// The API can't filter by date and doesn't guarantee a sort order, so every page is needed.
func getTransactionsSince(since string, client *comdirect.Client, accountID string) *comdirect.AccountTransactions {
	const dateLayout = "2006-01-02"
	ctx, cancel := contextWithTimeout()
	defer cancel()

	s, err := time.Parse(dateLayout, since)
	if err != nil {
		log.Fatalf("Failed to parse date from command line: %s", err)
	}

	pageCount, err := strconv.Atoi(countFlag)
	if err != nil || pageCount <= 0 {
		log.Fatalf("Invalid page count %q: must be a positive number", countFlag)
	}

	transactions := &comdirect.AccountTransactions{}
	for {
		options := comdirect.NewOptions().
			Set(comdirect.PagingCountQueryKey, fmt.Sprint(pageCount)).
			Set(comdirect.PagingFirstQueryKey, fmt.Sprint(len(transactions.Values)))

		page, err := client.Transactions(ctx, accountID, options)
		if err != nil {
			log.Fatalf("Error retrieving transactions: %v", err)
		}

		transactions.Paging.Matches = page.Paging.Matches
		transactions.Values = append(transactions.Values, page.Values...)
		if len(page.Values) == 0 || len(transactions.Values) >= page.Paging.Matches {
			break
		}
	}

	transactions, err = transactions.FilterSince(s)
	if err != nil {
		log.Fatalf("Error filtering transactions by date: %v", err)
	}
	return transactions
}

func printJSON(v interface{}) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(b))
}

func printTransactionCSV(transactions *comdirect.AccountTransactions) {
	table := csv.NewWriter(os.Stdout)
	table.Write(transactionHeader)
	for _, t := range transactions.Values {
		holderName := truncate(t.Remitter.HolderName, 30)
		if holderName == "" {
			holderName = "N/A"
		}
		table.Write([]string{holderName, t.Creditor.HolderName, t.BookingDate, t.BookingStatus, t.TransactionType.Text, formatAmountValue(t.Amount), t.Amount.Unit})
	}
	table.Flush()
}
func printTransactionTable(transactions *comdirect.AccountTransactions) {
	table := newTable(transactionHeader, alignLeft, alignLeft, alignLeft, alignLeft, alignLeft, alignRight)
	table.SetCaption(fmt.Sprintf("%d out of %d", len(transactions.Values), transactions.Paging.Matches))
	for _, t := range transactions.Values {
		holderName := truncate(t.Remitter.HolderName, 30)
		if holderName == "" {
			holderName = "N/A"
		}
		table.Append([]string{holderName, t.Creditor.HolderName, t.BookingDate, t.BookingStatus, t.TransactionType.Text, formatAmountValue(t.Amount), t.Amount.Unit})
	}
	table.Render()
}
