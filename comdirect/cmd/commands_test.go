package cmd

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/jsattler/go-comdirect/pkg/comdirect"
	"github.com/spf13/cobra"
)

const (
	giroID    = "AAAAAAAAAAAAAAAAAAAAAAAAAAAA1111"
	savingsID = "BBBBBBBBBBBBBBBBBBBBBBBBBBBB2222"
	depotID   = "CCCCCCCCCCCCCCCCCCCCCCCCCCCC3333"
)

// fakeClient serves pages of at most 3 values, like the API does with a larger page size.
type fakeClient struct {
	apiClient
	booked     []comdirect.AccountTransaction
	pending    []comdirect.AccountTransaction
	documents  []comdirect.Document
	accountID  string
	depotID    string
	downloaded []string
}

func (f *fakeClient) Balances(context.Context) (*comdirect.AccountBalances, error) {
	return &comdirect.AccountBalances{Values: []comdirect.AccountBalance{
		{AccountId: giroID, Account: comdirect.Account{Iban: "DE00 0000 4711", AccountDisplayID: "12345678"}},
		{AccountId: savingsID, Account: comdirect.Account{Iban: "DE00 0000 4712", AccountDisplayID: "99995678"}},
	}}, nil
}

func (f *fakeClient) Balance(_ context.Context, id string) (*comdirect.AccountBalance, error) {
	f.accountID = id
	return &comdirect.AccountBalance{AccountId: id}, nil
}

func (f *fakeClient) Depots(context.Context) (*comdirect.Depots, error) {
	return &comdirect.Depots{Values: []comdirect.Depot{{DepotId: depotID}}}, nil
}

func (f *fakeClient) DepotPositions(_ context.Context, id string, _ ...*comdirect.Options) (*comdirect.DepotPositions, error) {
	f.depotID = id
	return &comdirect.DepotPositions{}, nil
}

func (f *fakeClient) Transactions(_ context.Context, id string, options ...*comdirect.Options) (*comdirect.AccountTransactions, error) {
	f.accountID = id
	first := options[0].Get(comdirect.PagingFirstQueryKey)
	values := append(slices.Clone(f.pending), f.booked...)
	switch options[0].Get(comdirect.TransactionStateQueryKey) {
	case "NOTBOOKED":
		values = f.pending
	case "BOOKED":
		values = f.booked
	default:
		if first != "" {
			return nil, &comdirect.ResponseError{StatusCode: 422}
		}
	}
	return &comdirect.AccountTransactions{Values: page(values, first), Paging: comdirect.Paging{Matches: len(values)}}, nil
}

func (f *fakeClient) Documents(_ context.Context, options ...*comdirect.Options) (*comdirect.Documents, error) {
	return &comdirect.Documents{
		Values: page(f.documents, options[0].Get(comdirect.PagingFirstQueryKey)),
		Paging: comdirect.Paging{Matches: len(f.documents)},
	}, nil
}

func (f *fakeClient) DownloadDocument(_ context.Context, d *comdirect.Document, _ string) error {
	f.downloaded = append(f.downloaded, d.Name)
	return nil
}

func page[T any](values []T, first string) []T {
	i, _ := strconv.Atoi(first)
	i = min(i, len(values))
	return slices.Clone(values[i:min(i+3, len(values))])
}

func useFakeClient(t *testing.T) *fakeClient {
	t.Helper()
	t.Setenv(accountEnv, "")
	t.Setenv(depotEnv, "")
	f := &fakeClient{pending: []comdirect.AccountTransaction{{Reference: "P", BookingStatus: "NOTBOOKED"}}}
	for i := 1; i <= 8; i++ {
		f.booked = append(f.booked, comdirect.AccountTransaction{
			Reference: fmt.Sprintf("T%d", i), BookingStatus: "BOOKED", BookingDate: fmt.Sprintf("2026-01-%02d", i),
		})
		f.documents = append(f.documents, comdirect.Document{DocumentID: fmt.Sprintf("DOC-%04d", i), Name: fmt.Sprintf("doc%d", i)})
	}
	previous := newClient
	newClient = func(*cobra.Command) (apiClient, error) { return f, nil }
	t.Cleanup(func() { newClient = previous })
	return f
}

func TestAccountTransactionList(t *testing.T) {
	tests := []struct {
		args string
		want string
	}{
		{"account-transaction list -a 4711", "P T1 T2 T3 T4 T5 T6 T7 T8"},
		{"account-transaction list -a 4711 --limit 5", "P T1 T2 T3 T4"},
		{"account-transaction list -a 4711 --all", "P T1 T2 T3 T4 T5 T6 T7 T8"},
		{"atx list -a 4711 --since 2026-01-06", "T6 T7 T8"},
		{"atx list -a 4711 --since 2026-01-04 --until 2026-01-05", "T4 T5"},
		{"atx list -a 4711 --since 2026-01-04 --limit 2", "T4 T5"},
		{"account transaction " + giroID + " --since 2026-01-07", "T7 T8"},
		{"account transaction " + giroID + " --index 6", "T7 T8"},
	}
	for _, tt := range tests {
		t.Run(tt.args, func(t *testing.T) {
			f := useFakeClient(t)
			code, stdout, stderr := run(t, tt.args, "-o csv --columns reference")
			if code != 0 {
				t.Fatalf("exit code = %d (stderr: %s)", code, stderr)
			}
			// cobra prints deprecation warnings to the writer of SetOut if there is one.
			_, records, _ := strings.Cut(stdout, "REFERENCE\n")
			if got := strings.Join(strings.Fields(records), " "); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
			if f.accountID != giroID {
				t.Errorf("account ID = %q, want %q", f.accountID, giroID)
			}
		})
	}
}

func TestResolveAccount(t *testing.T) {
	tests := []struct {
		name, flag, env string
		want            string
		wantCode        int
	}{
		{"full ID", savingsID, "", savingsID, 0},
		{"unlisted full ID", depotID, "", depotID, 0},
		{"ID ending", "2222", "", savingsID, 0},
		{"IBAN", "de0000004712", "", savingsID, 0},
		{"display ID", "12345678", "", giroID, 0},
		{"environment", "", "4712", savingsID, 0},
		{"flag before environment", "4711", "4712", giroID, 0},
		{"ambiguous ending", "5678", "", "", exitTarget},
		{"short ending", "222", "", "", exitTarget},
		{"unknown", "0815", "", "", exitTarget},
		{"no choice", "", "", "", exitTarget},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := useFakeClient(t)
			t.Setenv(accountEnv, tt.env)
			args := "account get"
			if tt.flag != "" {
				args += " --account " + tt.flag
			}
			code, _, stderr := run(t, args)
			if code != tt.wantCode {
				t.Errorf("exit code = %d, want %d (stderr: %s)", code, tt.wantCode, stderr)
			}
			if f.accountID != tt.want {
				t.Errorf("account ID = %q, want %q", f.accountID, tt.want)
			}
		})
	}
}

func TestDepotPositionList_UsesOnlyDepot(t *testing.T) {
	f := useFakeClient(t)
	if code, _, stderr := run(t, "depot-position list"); code != 0 {
		t.Fatalf("exit code = %d (stderr: %s)", code, stderr)
	}
	if f.depotID != depotID {
		t.Errorf("depot ID = %q, want %q", f.depotID, depotID)
	}
}

func TestDocumentDownload(t *testing.T) {
	tests := []struct {
		args     string
		want     string
		wantCode int
	}{
		{"document download --document DOC-0007 --document 0002", "doc2 doc7", 0},
		{"document download --all", "doc1 doc2 doc3 doc4 doc5 doc6 doc7 doc8", 0},
		{"document download --document DOC-0001 --document 9999", "", exitTarget},
		{"document DOC-0002 --download", "doc2", 0},
	}
	for _, tt := range tests {
		t.Run(tt.args, func(t *testing.T) {
			f := useFakeClient(t)
			code, _, stderr := run(t, tt.args)
			if code != tt.wantCode {
				t.Errorf("exit code = %d, want %d (stderr: %s)", code, tt.wantCode, stderr)
			}
			if got := strings.Join(f.downloaded, " "); got != tt.want {
				t.Errorf("downloaded %q, want %q", got, tt.want)
			}
		})
	}
}

func TestUniqueDocumentNames(t *testing.T) {
	got := uniqueDocumentNames([]comdirect.Document{
		{DocumentID: "1", Name: "report", DateCreation: "2026-01-01"},
		{DocumentID: "2", Name: "report", DateCreation: "2026-01-01"},
		{DocumentID: "3", Name: "report", DateCreation: "2026-01-02"},
	})
	var names []string
	for _, d := range got {
		names = append(names, d.Name)
	}
	if want := []string{"report-1", "report-2", "report"}; !slices.Equal(names, want) {
		t.Errorf("names = %v, want %v", names, want)
	}
}

func TestFetchPages_StopsOnRepeatedPage(t *testing.T) {
	_, _, err := fetchPages(0, func(int) ([]int, comdirect.Paging, error) {
		return []int{1, 2}, comdirect.Paging{Matches: 10}, nil
	})
	if err == nil {
		t.Error("expected an error")
	}
}

func TestCommandsAreNounVerb(t *testing.T) {
	for _, noun := range rootCmd.Commands() {
		if noun.Deprecated != "" || slices.Contains([]string{"version", "help", "completion"}, noun.Name()) {
			continue
		}
		if len(noun.Commands()) == 0 {
			t.Errorf("%s has no verbs", noun.Name())
		}
		for _, verb := range noun.Commands() {
			if verb.Deprecated == "" && len(verb.Commands()) != 0 {
				t.Errorf("%s has subcommands", verb.CommandPath())
			}
		}
	}
}
