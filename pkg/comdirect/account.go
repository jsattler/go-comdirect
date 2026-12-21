package comdirect

import (
	"context"
	"fmt"
	"log"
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
	AccountType      AccountType `json:"accountType"`
	Iban             string      `json:"iban"`
	CreditLimit      AmountValue `json:"creditLimit"`
}

type AccountType struct {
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
	Reference             string          `json:"reference"`
	BookingStatus         string          `json:"bookingStatus"`
	BookingDate           string          `json:"bookingDate"`
	Amount                AmountValue     `json:"amount"`
	Remitter              Remitter        `json:"remitter"`
	Deptor                string          `json:"deptor"`
	Creditor              Creditor        `json:"creditor"`
	ValutaDate            string          `json:"valutaDate"`
	DirectDebitCreditorID string          `json:"directDebitCreditorId"`
	DirectDebitMandateID  string          `json:"directDebitMandateId"`
	EndToEndReference     string          `json:"endToEndReference"`
	NewTransaction        bool            `json:"newTransaction"`
	RemittanceInfo        string          `json:"remittanceInfo"`
	TransactionType       TransactionType `json:"transactionType"`
}

type TransactionType struct {
	Key  string `json:"key"`
	Text string `json:"text"`
}

type Remitter struct {
	HolderName string `json:"holderName"`
}

type Creditor struct {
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

func (c *Client) Transactions(ctx context.Context, accountId string, options ...Options) (*AccountTransactions, error) {
	tr := &AccountTransactions{}
	err := c.get(ctx, fmt.Sprintf("/banking/v1/accounts/%s/transactions", accountId), options, tr)
	return tr, err
}

func (a *AccountTransactions) FilterSince(date time.Time) (*AccountTransactions, error) {
	filteredTransactions := &AccountTransactions{Paging: a.Paging}
	for _, v := range a.Values {
		if v.BookingStatus == "NOTBOOKED" {
			continue
		}
		const transactionDateLayout = "2006-01-02"
		d, err := time.Parse(transactionDateLayout, v.BookingDate)
		if err != nil {
			log.Fatalf("Failed to parse date from transaction: %s", err)
		}
		if d.Before(date) {
			break
		} else {
			filteredTransactions.Values = append(filteredTransactions.Values, v)
		}
	}
	return filteredTransactions, nil
}
