package cmd

import (
	"encoding/csv"
	"github.com/jsattler/go-comdirect/pkg/comdirect"
	"github.com/spf13/cobra"
	"log"
	"os"
)

var (
	depotCmd = &cobra.Command{
		Use:   "depot",
		Short: "list basic depot information",
		Run:   depot,
	}
)

func depot(cmd *cobra.Command, args []string) {
	client := initClient()
	ctx, cancel := contextWithTimeout()
	defer cancel()

	depots, err := client.Depots(ctx)
	if err != nil {
		log.Fatal(err)
	}
	switch formatFlag {
	case "json":
		printJSON(depots)
	case "markdown":
		printDepotsTable(depots)
	case "csv":
		printDepotsCSV(depots)
	default:
		printDepotsTable(depots)
	}
}

func printDepotsCSV(depots *comdirect.Depots) {
	table := csv.NewWriter(os.Stdout)
	table.Write([]string{"DEPOT ID", "DISPLAY ID", "HOLDER NAME", "CLIENT ID"})
	for _, d := range depots.Values {
		table.Write([]string{d.DepotId, d.DepotDisplayId, d.HolderName, d.ClientId})
	}
	table.Flush()
}
func printDepotsTable(depots *comdirect.Depots) {
	table := newTable([]string{"DEPOT ID", "DISPLAY ID", "HOLDER NAME", "CLIENT ID"})
	for _, d := range depots.Values {
		table.Append([]string{d.DepotId, d.DepotDisplayId, d.HolderName, d.ClientId})
	}
	table.Render()
}
