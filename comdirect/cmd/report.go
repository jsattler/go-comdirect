package cmd

import (
	"github.com/jsattler/go-comdirect/pkg/comdirect"
	"github.com/spf13/cobra"
)

var (
	reportColumns = []column[comdirect.Report]{
		{key: "id", header: "ID", value: func(r comdirect.Report) string { return r.ProductID }},
		{key: "type", header: "TYPE", value: func(r comdirect.Report) string { return r.ProductType }},
		{key: "balance", header: "BALANCE", align: alignRight, value: reportBalance},
	}

	reportCmd = &cobra.Command{
		Use:   "report",
		Short: "list aggregated account information",
		RunE:  report,
	}
)

func report(cmd *cobra.Command, args []string) error {
	p, err := newPrinter(cmd, reportColumns)
	if err != nil {
		return err
	}
	client, err := initClient(cmd)
	if err != nil {
		return err
	}
	ctx, cancel := contextWithTimeout(cmd)
	defer cancel()
	reports, err := client.Reports(ctx)
	if err != nil {
		return err
	}
	return p.print(result[comdirect.Report]{
		raw:  reports,
		rows: reports.Values,
		footer: map[string]string{
			"type":    "TOTAL",
			"balance": formatAmountValue(reports.ReportAggregated.BalanceEUR),
		},
	})
}

func reportBalance(r comdirect.Report) string {
	if r.Balance.Balance.Value == "" {
		return formatAmountValue(r.Balance.PrevDayValue)
	}
	return formatAmountValue(r.Balance.Balance)
}
