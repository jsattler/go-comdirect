package cmd

import (
	"context"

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
		Use:     "report",
		Aliases: []string{"reports"},
		Short:   "show balances across all products",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			warnDeprecated(cmd, "comdirect report list")
			return reportList(cmd, args)
		},
	}

	reportListCmd = &cobra.Command{
		Use:   "list",
		Short: "list the balances of all products with their total",
		Args:  cobra.NoArgs,
		RunE:  reportList,
	}
)

func reportList(cmd *cobra.Command, args []string) error {
	p, err := newPrinter(cmd, reportColumns)
	if err != nil {
		return err
	}
	client, err := newClient(cmd)
	if err != nil {
		return err
	}
	reports, err := request(cmd, func(ctx context.Context) (*comdirect.Reports, error) {
		return client.Reports(ctx)
	})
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
