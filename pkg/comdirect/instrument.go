package comdirect

import (
	"context"
	"fmt"
)

type Instrument struct {
	InstrumentID string     `json:"instrumentId"`
	WKN          string     `json:"wkn"`
	ISIN         string     `json:"isin"`
	Mnemonic     string     `json:"mnemonic"`
	Name         string     `json:"name"`
	ShortName    string     `json:"shortName"`
	StaticData   StaticData `json:"staticData"`
	// OrderDimensions is only set when requested with the with-attr=orderDimensions option.
	OrderDimensions *Dimension `json:"orderDimensions,omitempty"`
}

type Instruments struct {
	Paging Paging       `json:"paging"`
	Values []Instrument `json:"values"`
}

type StaticData struct {
	Notation               string `json:"notation"`
	Currency               string `json:"currency"`
	InstrumentType         string `json:"instrumentType"`
	PriipsRelevant         bool   `json:"priipsRelevant"`
	KidAvailable           bool   `json:"kidAvailable"`
	ShippingWaiverRequired bool   `json:"shippingWaiverRequired"`
	FundRedemptionLimited  bool   `json:"fundRedemptionLimited"`
}

// Instrument retrieves instrument information by WKN, ISIN or mnemonic
func (c *Client) Instrument(ctx context.Context, instrument string, options ...*Options) (*Instruments, error) {
	instruments := &Instruments{}
	err := c.get(ctx, fmt.Sprintf("/brokerage/v1/instruments/%s", instrument), options, instruments)
	return instruments, err
}
