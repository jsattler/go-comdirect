package cmd

import (
	"context"

	"github.com/jsattler/go-comdirect/pkg/comdirect"
	"github.com/spf13/cobra"
)

// apiClient is the part of comdirect.Client that is used by the commands.
type apiClient interface {
	Balance(ctx context.Context, accountID string) (*comdirect.AccountBalance, error)
	Balances(ctx context.Context) (*comdirect.AccountBalances, error)
	Transactions(ctx context.Context, accountID string, options ...*comdirect.Options) (*comdirect.AccountTransactions, error)
	Depots(ctx context.Context) (*comdirect.Depots, error)
	DepotPosition(ctx context.Context, depotID string, positionID string, options ...*comdirect.Options) (*comdirect.DepotPosition, error)
	DepotPositions(ctx context.Context, depotID string, options ...*comdirect.Options) (*comdirect.DepotPositions, error)
	Documents(ctx context.Context, options ...*comdirect.Options) (*comdirect.Documents, error)
	DownloadDocument(ctx context.Context, document *comdirect.Document, folder string) error
	Reports(ctx context.Context, options ...*comdirect.Options) (*comdirect.Reports, error)
}

// newClient is replaced in tests.
var newClient = func(cmd *cobra.Command) (apiClient, error) {
	return initClient(cmd)
}

// request calls fn with a context that ends after --timeout.
func request[T any](cmd *cobra.Command, fn func(ctx context.Context) (T, error)) (T, error) {
	ctx, cancel := contextWithTimeout(cmd)
	defer cancel()
	return fn(ctx)
}
