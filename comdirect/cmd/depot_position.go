package cmd

import (
	"context"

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

	depotPositionCmd = newNounCmd("depot-position", "show depot positions", "depot-positions", "pos")

	depotPositionListCmd = &cobra.Command{
		Use:   "list",
		Short: "list the positions of a depot",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return listPositions(cmd, resolveDepot)
		},
	}

	depotPositionGetCmd = &cobra.Command{
		Use:   "get",
		Short: "show a position of a depot",
		Args:  cobra.NoArgs,
		RunE:  depotPositionGet,
	}

	positionCmd = &cobra.Command{
		Use:        "position",
		Short:      "list depot position information",
		Deprecated: "use 'comdirect depot-position list --depot <id>' instead",
		Args:       cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return listPositions(cmd, func(*cobra.Command, apiClient) (string, error) { return args[0], nil })
		},
	}
)

func listPositions(cmd *cobra.Command, resolve func(*cobra.Command, apiClient) (string, error)) error {
	p, err := newPrinter(cmd, positionColumns)
	if err != nil {
		return err
	}
	client, err := newClient(cmd)
	if err != nil {
		return err
	}
	depotID, err := resolve(cmd, client)
	if err != nil {
		return err
	}
	positions, err := request(cmd, func(ctx context.Context) (*comdirect.DepotPositions, error) {
		return client.DepotPositions(ctx, depotID)
	})
	if err != nil {
		return err
	}
	return p.print(result[comdirect.DepotPosition]{raw: positions, rows: positions.Values})
}

func depotPositionGet(cmd *cobra.Command, args []string) error {
	p, err := newPrinter(cmd, positionColumns)
	if err != nil {
		return err
	}
	client, err := newClient(cmd)
	if err != nil {
		return err
	}
	depotID, err := resolveDepot(cmd, client)
	if err != nil {
		return err
	}
	position, err := request(cmd, func(ctx context.Context) (*comdirect.DepotPosition, error) {
		return client.DepotPosition(ctx, depotID, positionFlag)
	})
	if err != nil {
		return err
	}
	return p.print(result[comdirect.DepotPosition]{raw: position, rows: []comdirect.DepotPosition{*position}})
}
