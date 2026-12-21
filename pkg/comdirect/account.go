package comdirect

import (
	"context"
	"fmt"
	"time"
)

type AccountBalance struct {
	Account                Account     `json:"account"`
	AccountId              string      `json:"accountId"`
	Balance                AmountValue `json:"balance"`
	BalanceEUR             AmountValue `json:"balanceEUR"`
	AvailableCashAmount    AmountValue `json:"availableCashAmount"`
	AvailableCashAmountEUR AmountValue `json:"availableCashAmountEUR"`
}

type Account struct {
	AccountID        string      `json:"accountId"`
	AccountDisplayID string      `json:"accountDisplayId"`
	Currency         string      `json:"currency"`
	ClientID         string      `json:"clientId"`
	AccountType      EnumText    `json:"accountType"`
	Iban             string      `json:"iban"`
	CreditLimit      AmountValue `json:"creditLimit"`
}

// EnumText holds a unique key and its German display text.
type EnumText struct {
	Key  string `json:"key"`
	Text string `json:"text"`
}

type AccountBalances struct {
	Paging Paging           `json:"paging"`
	Values []AccountBalance `json:"values"`
}

type AccountTransactions struct {
	Paging Paging               `json:"paging"`
	Values []AccountTransaction `json:"values"`
}

type AccountTransaction struct {
	Reference     string             `json:"reference"`
	BookingStatus string             `json:"bookingStatus"`
	BookingDate   string             `json:"bookingDate"`
	Amount        AmountValue        `json:"amount"`
	Remitter      AccountInformation `json:"remitter"`
	// The comdirect REST API spells this field "deptor".
	Debtor                AccountInformation `json:"deptor"`
	Creditor              AccountInformation `json:"creditor"`
	ValutaDate            string             `json:"valutaDate"`
	DirectDebitCreditorID string             `json:"directDebitCreditorId"`
	DirectDebitMandateID  string             `json:"directDebitMandateId"`
	EndToEndReference     string             `json:"endToEndReference"`
	NewTransaction        bool               `json:"newTransaction"`
	RemittanceInfo        string             `json:"remittanceInfo"`
	TransactionType       EnumText           `json:"transactionType"`
}

// AccountInformation identifies the account of a remitter, debtor or creditor.
type AccountInformation struct {
	HolderName string `json:"holderName"`
	Iban       string `json:"iban"`
	Bic        string `json:"bic"`
}

func (c *Client) Balances(ctx context.Context) (*AccountBalances, error) {
	accountBalances := &AccountBalances{}
	err := c.get(ctx, "/banking/clients/user/v2/accounts/balances", nil, accountBalances)
	return accountBalances, err
}

func (c *Client) Balance(ctx context.Context, accountId string) (*AccountBalance, error) {
	accountBalance := &AccountBalance{}
	err := c.get(ctx, fmt.Sprintf("/banking/v2/accounts/%s/balances", accountId), nil, accountBalance)
	return accountBalance, err
}

func (c *Client) Transactions(ctx context.Context, accountId string, options ...*Options) (*AccountTransactions, error) {
	tr := &AccountTransactions{}
	err := c.get(ctx, fmt.Sprintf("/banking/v1/accounts/%s/transactions", accountId), options, tr)
	return tr, err
}

// FilterSince returns the booked transactions with a booking date on or after date.
// Transactions that are not booked yet are left out. The order of the transactions is kept,
// and no particular sort order is assumed. An error is returned if a booking date can't be parsed.
func (a *AccountTransactions) FilterSince(date time.Time) (*AccountTransactions, error) {
	const transactionDateLayout = "2006-01-02"
	filteredTransactions := &AccountTransactions{Paging: a.Paging}
	for _, v := range a.Values {
		if v.BookingStatus == "NOTBOOKED" {
			continue
		}
		d, err := time.Parse(transactionDateLayout, v.BookingDate)
		if err != nil {
			return nil, fmt.Errorf("comdirect: failed to parse booking date of transaction %q: %w", v.Reference, err)
		}
		if d.Before(date) {
			continue
		}
		filteredTransactions.Values = append(filteredTransactions.Values, v)
	}
	return filteredTransactions, nil
}
