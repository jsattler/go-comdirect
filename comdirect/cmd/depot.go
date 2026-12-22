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
		Use:     "depot",
		Aliases: []string{"depots"},
		Short:   "show depots",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			warnDeprecated(cmd, "comdirect depot list")
			return depotList(cmd, args)
		},
	}

	depotListCmd = &cobra.Command{
		Use:   "list",
		Short: "list all depots",
		Args:  cobra.NoArgs,
		RunE:  depotList,
	}
)

func depotList(cmd *cobra.Command, args []string) error {
	p, err := newPrinter(cmd, depotColumns)
	if err != nil {
		return err
	}
	client, err := newClient(cmd)
	if err != nil {
		return err
	}
	depots, err := request(cmd, client.Depots)
	if err != nil {
		return err
	}
	return p.print(result[comdirect.Depot]{raw: depots, rows: depots.Values})
}
