package comdirect

import (
	"context"
)

type Report struct {
	ProductID            string        `json:"productId"`
	ProductType          string        `json:"productType"`
	TargetClientID       string        `json:"targetClientId"`
	ClientConnectionType string        `json:"clientConnectionType"`
	Balance              ReportBalance `json:"balance"`
}

type ReportBalance struct {
	Account                Account     `json:"account"`
	AccountId              string      `json:"accountId"`
	Balance                AmountValue `json:"balance"`
	BalanceEUR             AmountValue `json:"balanceEUR"`
	AvailableCashAmount    AmountValue `json:"availableCashAmount"`
	AvailableCashAmountEUR AmountValue `json:"availableCashAmountEUR"`
	Depot                  Depot       `json:"depot"`
	DepotID                string      `json:"depotId"`
	DateLastUpdate         string      `json:"dateLastUpdate"`
	PrevDayValue           AmountValue `json:"prevDayValue"`
}

type ReportAggregated struct {
	BalanceEUR             AmountValue `json:"balanceEUR"`
	AvailableCashAmountEUR AmountValue `json:"availableCashAmountEUR"`
}

type Reports struct {
	Paging           Paging           `json:"paging"`
	ReportAggregated ReportAggregated `json:"aggregated"`
	Values           []Report         `json:"values"`
}

// Reports returns the balance for all available accounts.
func (c *Client) Reports(ctx context.Context, options ...*Options) (*Reports, error) {
	reports := &Reports{}
	err := c.get(ctx, "/reports/participants/user/v1/allbalances", options, reports)
	return reports, err
}
