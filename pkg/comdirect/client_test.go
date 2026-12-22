package comdirect

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

const testAccessToken = "test-token"

// newTestServer starts a fake comdirect API and returns an httpClient pointing at it.
func newTestServer(t *testing.T, handler http.HandlerFunc) *httpClient {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	base, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	h := newHTTPClient()
	h.Client = *srv.Client()
	h.baseURL = base
	return h
}

func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	auth := NewAuthentication(AccessToken{AccessToken: testAccessToken, ExpiresIn: 600}, "test-session", time.Now())
	c := NewWithAuthentication(auth)
	c.http = newTestServer(t, handler)
	return c
}

func writeJSON(t *testing.T, w http.ResponseWriter, v interface{}) {
	t.Helper()
	w.Header().Set(contentTypeHeaderKey, "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		t.Error(err)
	}
}

func TestClient_Transactions_SendsHeadersAndOptions(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/banking/v1/accounts/acc-1/transactions" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		if got := r.URL.Query().Get(PagingCountQueryKey); got != "5" {
			t.Errorf("expected paging-count 5, got %q", got)
		}
		if got := r.Header.Get(authorizationHeaderKey); got != bearerPrefix+testAccessToken {
			t.Errorf("unexpected Authorization header %q", got)
		}
		var info requestInfo
		if err := json.Unmarshal([]byte(r.Header.Get(httpRequestInfoHeaderKey)), &info); err != nil {
			t.Errorf("invalid request info header: %v", err)
		}
		if info.ClientRequestID.SessionID != "test-session" {
			t.Errorf("unexpected session ID %q", info.ClientRequestID.SessionID)
		}
		writeJSON(t, w, AccountTransactions{
			Paging: Paging{Matches: 1},
			Values: []AccountTransaction{{Reference: "ref-1"}},
		})
	})

	options := NewOptions().Set(PagingCountQueryKey, "5")
	transactions, err := c.Transactions(context.Background(), "acc-1", options)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(transactions.Values) != 1 || transactions.Values[0].Reference != "ref-1" {
		t.Errorf("unexpected transactions: %+v", transactions)
	}
}

func TestClient_DepotPositions_PassesOptions(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get(WithAttrQueryKey); got != "instrument" {
			t.Errorf("expected with-attr=instrument, got %q", got)
		}
		writeJSON(t, w, DepotPositions{})
	})

	var options Options
	options.Add(WithAttrQueryKey, "instrument")
	if _, err := c.DepotPositions(context.Background(), "depot-1", &options); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestClient_Instrument_SendsRepeatedWithAttr(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		got := r.URL.Query()[WithAttrQueryKey]
		want := []string{"orderDimensions", "fundDistribution"}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("expected with-attr %v, got %v", want, got)
		}
		writeJSON(t, w, Instruments{})
	})

	options := NewOptions().
		Add(WithAttrQueryKey, "orderDimensions").
		Add(WithAttrQueryKey, "fundDistribution")
	if _, err := c.Instrument(context.Background(), "DE0005428007", options, nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestOptions(t *testing.T) {
	var o Options
	if got := o.Get(PagingCountQueryKey); got != "" {
		t.Errorf("expected empty value on zero Options, got %q", got)
	}
	o.Del(PagingCountQueryKey)

	o.Add(WithAttrQueryKey, "a").Add(WithAttrQueryKey, "b")
	if got := o.Values()[WithAttrQueryKey]; !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Errorf("Add: expected [a b], got %v", got)
	}

	o.Set(WithAttrQueryKey, "c")
	if got := o.Values()[WithAttrQueryKey]; !reflect.DeepEqual(got, []string{"c"}) {
		t.Errorf("Set: expected [c], got %v", got)
	}

	o.Values()[WithAttrQueryKey][0] = "mutated"
	if got := o.Get(WithAttrQueryKey); got != "c" {
		t.Errorf("Values: expected a copy, but Options changed to %q", got)
	}

	o.Del(WithAttrQueryKey)
	if got := o.Values(); len(got) != 0 {
		t.Errorf("Del: expected no values, got %v", got)
	}
}

func TestClient_ErrorStatusReturnsResponseError(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"code":"unauthorized"}`, http.StatusUnauthorized)
	})

	_, err := c.Balances(context.Background())
	var respErr *ResponseError
	if !errors.As(err, &respErr) {
		t.Fatalf("expected *ResponseError, got %v", err)
	}
	if respErr.StatusCode != http.StatusUnauthorized {
		t.Errorf("expected status 401, got %d", respErr.StatusCode)
	}
}

func TestClient_Orders_ReturnsError(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})

	if _, err := c.Orders(context.Background(), "depot-1"); err == nil {
		t.Fatal("expected an error, got nil")
	}
}

func TestClient_NotAuthenticated(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("no request expected without authentication")
	})
	c.authentication = nil

	if _, err := c.Depots(context.Background()); !errors.Is(err, ErrNotAuthenticated) {
		t.Errorf("expected ErrNotAuthenticated, got %v", err)
	}
}

func TestClient_Balance_UsesContext(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("no request expected with a cancelled context")
	})

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := c.Balance(ctx, "acc-1"); err == nil {
		t.Fatal("expected an error for a cancelled context, got nil")
	}
}

func TestClient_DownloadDocument(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/messages/v2/documents/doc-1" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		if got := r.Header.Get(acceptHeaderKey); got != "application/pdf" {
			t.Errorf("unexpected Accept header %q", got)
		}
		_, _ = w.Write([]byte("%PDF-content"))
	})

	dir := t.TempDir()
	doc := &Document{DocumentID: "doc-1", Name: "Monthly Statement", DateCreation: "2026-01-31", MimeType: "application/pdf"}
	if err := c.DownloadDocument(context.Background(), doc, dir); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	content, err := os.ReadFile(filepath.Join(dir, "2026-01-31-Monthly_Statement.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "%PDF-content" {
		t.Errorf("unexpected file content %q", content)
	}
}

func TestClient_DownloadDocument_ErrorStatus(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})

	dir := t.TempDir()
	doc := &Document{DocumentID: "doc-1", Name: "x", DateCreation: "2026-01-31", MimeType: "application/pdf"}
	if err := c.DownloadDocument(context.Background(), doc, dir); err == nil {
		t.Fatal("expected an error, got nil")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("expected no files to be written, found %d", len(entries))
	}
}

func TestNewWithAuthenticator_SharesHTTPClient(t *testing.T) {
	authenticator := NewAuthenticator(&AuthOptions{})
	c := NewWithAuthenticator(authenticator)
	if c.http != authenticator.http {
		t.Error("expected client and authenticator to share the HTTP client")
	}
}

func TestAuthenticator_Authenticate_InvalidCredentials(t *testing.T) {
	authenticator := NewAuthenticator(&AuthOptions{Username: "user", Password: "wrong"})
	authenticator.http = newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != oauthTokenPath {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		http.Error(w, `{"error":"invalid_grant"}`, http.StatusUnauthorized)
	})

	_, err := authenticator.Authenticate(context.Background())
	var respErr *ResponseError
	if !errors.As(err, &respErr) || respErr.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected a 401 *ResponseError, got %v", err)
	}
}

func TestAuthenticator_Refresh_KeepsTokenOnFailure(t *testing.T) {
	authenticator := NewAuthenticator(&AuthOptions{})
	authenticator.http = newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	})

	auth := NewAuthentication(AccessToken{AccessToken: "old", RefreshToken: "refresh"}, "session", time.Now())
	refreshed, err := authenticator.Refresh(context.Background(), *auth)
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
	if refreshed.AccessToken().AccessToken != "old" {
		t.Errorf("expected the old access token to be kept, got %q", refreshed.AccessToken().AccessToken)
	}
}

func TestDocumentFileName(t *testing.T) {
	tests := []struct {
		name     string
		document Document
		want     string
	}{
		{"pdf", Document{Name: "Monthly Statement", DateCreation: "2026-01-31", MimeType: "application/pdf"}, "2026-01-31-Monthly_Statement.pdf"},
		{"keeps umlauts", Document{Name: "Steuerbescheinigung Müller", DateCreation: "2026-01-31", MimeType: "application/pdf"}, "2026-01-31-Steuerbescheinigung_Müller.pdf"},
		{"path separators", Document{Name: "../../etc/passwd", DateCreation: "2026-01-31", MimeType: "text/html"}, "2026-01-31-.._.._etc_passwd.html"},
		{"media type parameters", Document{Name: "x", DateCreation: "2026-01-31", MimeType: "text/html; charset=utf-8"}, "2026-01-31-x.html"},
		{"invalid media type", Document{Name: "x", DateCreation: "2026-01-31", MimeType: "pdf"}, "2026-01-31-x"},
		{"empty media type", Document{Name: "x", DateCreation: "2026-01-31"}, "2026-01-31-x"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := documentFileName(&tt.document); got != tt.want {
				t.Errorf("documentFileName() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestAccountTransactions_FilterSince(t *testing.T) {
	transactions := &AccountTransactions{Values: []AccountTransaction{
		{Reference: "pending", BookingStatus: "NOTBOOKED"},
		{Reference: "new", BookingStatus: "BOOKED", BookingDate: "2026-02-01"},
		{Reference: "old", BookingStatus: "BOOKED", BookingDate: "2025-12-31"},
		{Reference: "same-day", BookingStatus: "BOOKED", BookingDate: "2026-01-01"},
	}}

	filtered, err := transactions.FilterSince(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var got []string
	for _, v := range filtered.Values {
		got = append(got, v.Reference)
	}
	if want := []string{"new", "same-day"}; !reflect.DeepEqual(got, want) {
		t.Errorf("expected %v, got %v", want, got)
	}
}

func TestAccountTransactions_FilterSince_InvalidDate(t *testing.T) {
	transactions := &AccountTransactions{Values: []AccountTransaction{
		{Reference: "ref-1", BookingStatus: "BOOKED", BookingDate: "31.01.2026"},
	}}

	if _, err := transactions.FilterSince(time.Now()); err == nil {
		t.Fatal("expected an error for an invalid booking date, got nil")
	}
}

func TestClient_RefreshAndRevoke_WithoutAuthentication(t *testing.T) {
	c := NewWithAuthOptions(&AuthOptions{})
	if _, err := c.Refresh(context.Background()); !errors.Is(err, ErrNotAuthenticated) {
		t.Errorf("Refresh: expected ErrNotAuthenticated, got %v", err)
	}
	if err := c.Revoke(context.Background()); !errors.Is(err, ErrNotAuthenticated) {
		t.Errorf("Revoke: expected ErrNotAuthenticated, got %v", err)
	}
}

func TestClient_Instrument_PassesOptions(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/brokerage/v1/instruments/DE0005428007" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		if got := r.URL.Query().Get(WithAttrQueryKey); got != "orderDimensions" {
			t.Errorf("expected with-attr=orderDimensions, got %q", got)
		}
		writeJSON(t, w, Instruments{Paging: Paging{Matches: 1}, Values: []Instrument{{WKN: "542800"}}})
	})

	options := NewOptions().Add(WithAttrQueryKey, "orderDimensions")
	instruments, err := c.Instrument(context.Background(), "DE0005428007", options)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if instruments.Paging.Matches != 1 || len(instruments.Values) != 1 || instruments.Values[0].WKN != "542800" {
		t.Errorf("unexpected instruments: %+v", instruments)
	}
}

func TestClient_DimensionsAndOrders_UseContext(t *testing.T) {
	c := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("no request expected with a cancelled context")
	})

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := c.Dimensions(ctx); err == nil {
		t.Error("Dimensions: expected an error for a cancelled context, got nil")
	}
	if _, err := c.Orders(ctx, "depot-1"); err == nil {
		t.Error("Orders: expected an error for a cancelled context, got nil")
	}
}

func TestClient_Revoke(t *testing.T) {
	called := false
	h := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		called = true
		if r.Method != http.MethodDelete || r.URL.Path != "/oauth/revoke" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get(authorizationHeaderKey); got != bearerPrefix+testAccessToken {
			t.Errorf("unexpected authorization header %q", got)
		}
		w.WriteHeader(http.StatusNoContent)
	})
	authenticator := NewAuthenticator(&AuthOptions{})
	authenticator.http = h
	c := NewWithAuthenticator(authenticator)
	c.authentication = NewAuthentication(AccessToken{AccessToken: testAccessToken, ExpiresIn: 600}, "session", time.Now())

	if err := c.Revoke(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Error("expected a revoke request")
	}
	if c.IsAuthenticated() {
		t.Error("expected the client to be logged out")
	}
}
