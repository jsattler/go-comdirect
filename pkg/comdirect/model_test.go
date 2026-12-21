package comdirect

import (
	"encoding/json"
	"strings"
	"testing"
)

// The JSON in these tests follows the comdirect REST API swagger spec. Types the spec
// describes as wrapper objects (DateString, PercentageString, ...) are plain strings in
// actual API responses.

func TestDecodeAccountTransaction(t *testing.T) {
	const body = `{
		"reference": "ref-1",
		"bookingStatus": "BOOKED",
		"bookingDate": "2026-01-31",
		"amount": {"value": "-12.34", "unit": "EUR"},
		"remitter": {"holderName": "Erika Mustermann"},
		"deptor": {"holderName": "Max Mustermann", "iban": "DE02120300000000202051", "bic": "BYLADEM1001"},
		"creditor": {"holderName": "Shop GmbH", "iban": "DE02500105170137075030", "bic": "INGDDEFFXXX"},
		"transactionType": {"key": "DIRECT_DEBIT", "text": "Lastschrift"}
	}`

	var tr AccountTransaction
	if err := json.Unmarshal([]byte(body), &tr); err != nil {
		t.Fatalf("failed to decode transaction: %v", err)
	}
	if tr.Debtor.Iban != "DE02120300000000202051" {
		t.Errorf("unexpected debtor: %+v", tr.Debtor)
	}
	if tr.Remitter.HolderName != "Erika Mustermann" || tr.Creditor.Bic != "INGDDEFFXXX" {
		t.Errorf("unexpected remitter or creditor: %+v, %+v", tr.Remitter, tr.Creditor)
	}
	if tr.TransactionType.Key != "DIRECT_DEBIT" {
		t.Errorf("unexpected transaction type: %+v", tr.TransactionType)
	}
}

func TestDecodeDepotTransaction(t *testing.T) {
	const body = `{
		"transactionId": "tx-1",
		"bookingDate": "2026-01-31",
		"quantity": {"value": "10", "unit": "XXX"},
		"executionPrice": {"value": "150.00", "unit": "USD"},
		"transactionType": "BUY",
		"fxRate": {"bid": {"value": "1.1752", "unit": "USD"}, "ask": {"value": "1.1757", "unit": "USD"}}
	}`

	var tr DepotTransaction
	if err := json.Unmarshal([]byte(body), &tr); err != nil {
		t.Fatalf("failed to decode depot transaction: %v", err)
	}
	if tr.FXRate.Bid.Value != "1.1752" || tr.FXRate.Ask.Unit != "USD" {
		t.Errorf("unexpected fx rate: %+v", tr.FXRate)
	}
	if tr.Quantity.Value != "10" {
		t.Errorf("unexpected quantity: %+v", tr.Quantity)
	}
}

func TestDecodeOrder(t *testing.T) {
	const body = `{
		"orderId": "order-1",
		"legNumber": 2,
		"orderType": "TRAILING_STOP_MARKET",
		"trailingLimitDistAbs": {"value": "5.00", "unit": "EUR"},
		"trailingLimitDistRel": "2.5",
		"executions": [{"executionId": "exec-1", "executionNumber": 1}]
	}`

	var order Order
	if err := json.Unmarshal([]byte(body), &order); err != nil {
		t.Fatalf("failed to decode order: %v", err)
	}
	if order.LegNumber != 2 || order.TrailingLimitDistAbs.Value != "5.00" {
		t.Errorf("unexpected order: %+v", order)
	}

	encoded, err := json.Marshal(order)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{`"orderId"`, `"quoteId"`, `"venueId"`, `"executionId"`} {
		if !strings.Contains(string(encoded), key) {
			t.Errorf("expected encoded order to contain %s: %s", key, encoded)
		}
	}
}

func TestDecodeVenueOrderTypes(t *testing.T) {
	const body = `{
		"venueId": "venue-1",
		"orderTypes": {
			"LIMIT": {"limitExtensions": ["FOK", "IOC"]},
			"STOP_LIMIT": {},
			"ONE_CANCELS_OTHER": {"tradingRestrictions": ["AO"]}
		}
	}`

	var venue Venue
	if err := json.Unmarshal([]byte(body), &venue); err != nil {
		t.Fatalf("failed to decode venue: %v", err)
	}
	if got := venue.OrderTypes["ONE_CANCELS_OTHER"].TradingRestrictions; len(got) != 1 || got[0] != "AO" {
		t.Errorf("unexpected ONE_CANCELS_OTHER options: %+v", got)
	}
	if _, ok := venue.OrderTypes["STOP_LIMIT"]; !ok {
		t.Error("expected STOP_LIMIT order type")
	}
	if len(venue.OrderTypes["LIMIT"].LimitExtensions) != 2 {
		t.Errorf("unexpected LIMIT options: %+v", venue.OrderTypes["LIMIT"])
	}
}
