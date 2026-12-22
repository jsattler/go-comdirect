package cmd

import (
	"github.com/jsattler/go-comdirect/pkg/comdirect"
	"github.com/spf13/cobra"
)

var (
	positionColumns = []column[comdirect.DepotPosition]{
		{key: "id", header: "POSITION ID", value: func(d comdirect.DepotPosition) string { return d.PositionId }},
		{key: "wkn", header: "WKN", value: func(d comdirect.DepotPosition) string { return d.Wkn }},
		{key: "quantity", header: "QUANTITY", align: alignRight, value: func(d comdirect.DepotPosition) string { return d.Quantity.Value }},
		{key: "price", header: "CURRENT PRICE", align: alignRight, value: func(d comdirect.DepotPosition) string { return d.CurrentPrice.Price.Value }},
		{key: "prev-day-rel", header: "PREVDAY %", align: alignRight, value: func(d comdirect.DepotPosition) string { return d.ProfitLossPrevDayRel }},
		{key: "purchase-rel", header: "PURCHASE %", align: alignRight, value: func(d comdirect.DepotPosition) string { return d.ProfitLossPurchaseRel }},
		{key: "purchase", header: "PURCHASE", align: alignRight, value: func(d comdirect.DepotPosition) string { return d.PurchaseValue.Value }},
		{key: "current", header: "CURRENT", align: alignRight, value: func(d comdirect.DepotPosition) string { return d.CurrentValue.Value }},
		{key: "purchase-price", header: "PURCHASE PRICE", align: alignRight, wide: true, value: func(d comdirect.DepotPosition) string { return d.PurchasePrice.Value }},
		{key: "currency", header: "CURRENCY", wide: true, value: func(d comdirect.DepotPosition) string { return d.CurrentValue.Unit }},
	}

	positionCmd = &cobra.Command{
		Use:   "position",
		Short: "list depot position information",
		Args:  cobra.MinimumNArgs(1),
		RunE:  position,
	}
)

func position(cmd *cobra.Command, args []string) error {
	p, err := newPrinter(cmd, positionColumns)
	if err != nil {
		return err
	}
	client, err := initClient(cmd)
	if err != nil {
		return err
	}
	ctx, cancel := contextWithTimeout(cmd)
	defer cancel()

	positions, err := client.DepotPositions(ctx, args[0])
	if err != nil {
		return err
	}
	return p.print(result[comdirect.DepotPosition]{raw: positions, rows: positions.Values})
}
