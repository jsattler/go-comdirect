package cmd

import (
	"github.com/jsattler/go-comdirect/pkg/comdirect"
	"github.com/spf13/cobra"
)

var (
	depotColumns = []column[comdirect.Depot]{
		{key: "id", header: "DEPOT ID", value: func(d comdirect.Depot) string { return d.DepotId }},
		{key: "display-id", header: "DISPLAY ID", value: func(d comdirect.Depot) string { return d.DepotDisplayId }},
		{key: "holder", header: "HOLDER NAME", value: func(d comdirect.Depot) string { return d.HolderName }},
		{key: "client-id", header: "CLIENT ID", value: func(d comdirect.Depot) string { return d.ClientId }},
		{key: "settlement-account", header: "SETTLEMENT ACCOUNT", wide: true, value: func(d comdirect.Depot) string { return d.DefaultSettlementAccountId }},
	}

	depotCmd = &cobra.Command{
		Use:   "depot",
		Short: "list basic depot information",
		Args:  cobra.NoArgs,
		RunE:  depot,
	}
)

func depot(cmd *cobra.Command, args []string) error {
	p, err := newPrinter(cmd, depotColumns)
	if err != nil {
		return err
	}
	client, err := initClient(cmd)
	if err != nil {
		return err
	}
	ctx, cancel := contextWithTimeout(cmd)
	defer cancel()

	depots, err := client.Depots(ctx)
	if err != nil {
		return err
	}
	return p.print(result[comdirect.Depot]{raw: depots, rows: depots.Values})
}
