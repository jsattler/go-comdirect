package cmd

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jsattler/go-comdirect/comdirect/keychain"
	"github.com/jsattler/go-comdirect/pkg/comdirect"
	"github.com/spf13/cobra"
	"github.com/zalando/go-keyring"
)

func newSession(token string, issued time.Time) *comdirect.Authentication {
	return comdirect.NewAuthentication(comdirect.AccessToken{AccessToken: token, RefreshToken: "refresh", ExpiresIn: 600}, "session", issued)
}

type fakeSessionClient struct {
	refreshErr error
	logins     int
}

func (f *fakeSessionClient) SetAuthentication(*comdirect.Authentication) error { return nil }

func (f *fakeSessionClient) Refresh(context.Context) (*comdirect.Authentication, error) {
	if f.refreshErr != nil {
		return nil, f.refreshErr
	}
	return newSession("refreshed", time.Now()), nil
}

func (f *fakeSessionClient) Authenticate(context.Context) (*comdirect.Authentication, error) {
	f.logins++
	return newSession("login", time.Now()), nil
}

func TestRenewSession(t *testing.T) {
	expired := newSession("old", time.Now().Add(-time.Hour))
	rejected := &comdirect.ResponseError{StatusCode: 401}
	tests := []struct {
		name       string
		expired    *comdirect.Authentication
		refreshErr error
		noInput    bool
		wantToken  string
		wantLogins int
		wantCode   int
	}{
		{"refresh", expired, nil, false, "refreshed", 0, 0},
		{"refresh without input", expired, nil, true, "refreshed", 0, 0},
		{"rejected refresh token", expired, rejected, false, "login", 1, 0},
		{"rejected refresh token without input", expired, rejected, true, "", 0, exitLoginRequired},
		{"network error", expired, errors.New("no network"), false, "", 0, exitFailure},
		{"no session", nil, nil, false, "login", 1, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			keyring.MockInit()
			noInputFlag = tt.noInput
			t.Cleanup(func() { noInputFlag = false })
			cmd := &cobra.Command{}
			cmd.SetContext(context.Background())
			cmd.SetErr(&bytes.Buffer{})
			client := &fakeSessionClient{refreshErr: tt.refreshErr}

			err := renewSession(cmd, client, tt.expired)
			if got := exitCode(err); got != tt.wantCode {
				t.Errorf("exit code = %d, want %d (%v)", got, tt.wantCode, err)
			}
			if client.logins != tt.wantLogins {
				t.Errorf("logins = %d, want %d", client.logins, tt.wantLogins)
			}
			var token string
			if stored, err := keychain.RetrieveAuthentication(); err == nil {
				token = stored.AccessToken().AccessToken
			}
			if token != tt.wantToken {
				t.Errorf("stored token = %q, want %q", token, tt.wantToken)
			}
		})
	}
}

func TestLogout(t *testing.T) {
	previous := revokeSession
	t.Cleanup(func() { revokeSession = previous })
	tests := []struct {
		name        string
		issued      time.Time
		revokeErr   error
		wantRevokes int
		wantWarning bool
	}{
		{"active", time.Now(), nil, 1, false},
		{"revoke fails", time.Now(), errors.New("no network"), 1, true},
		{"expired", time.Now().Add(-time.Hour), nil, 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			keyring.MockInit()
			if err := keychain.StoreAuthOptions(&comdirect.AuthOptions{Username: "user"}); err != nil {
				t.Fatal(err)
			}
			if err := storeSession(newSession("token", tt.issued)); err != nil {
				t.Fatal(err)
			}
			revokes := 0
			revokeSession = func(context.Context, *comdirect.Authentication) error {
				revokes++
				return tt.revokeErr
			}
			var stderr bytes.Buffer
			cmd := &cobra.Command{}
			cmd.SetContext(context.Background())
			cmd.SetErr(&stderr)

			if err := logout(cmd, nil); err != nil {
				t.Fatal(err)
			}
			if revokes != tt.wantRevokes {
				t.Errorf("revokes = %d, want %d", revokes, tt.wantRevokes)
			}
			if got := strings.Contains(stderr.String(), "Warning"); got != tt.wantWarning {
				t.Errorf("unexpected output %q", stderr.String())
			}
			if status, err := storedSessionStatus(); err != nil || status.Status != statusLoggedOut {
				t.Errorf("status = %v, %v, want %s", status, err, statusLoggedOut)
			}
		})
	}
}

func TestStoredSessionStatus(t *testing.T) {
	keyring.MockInit()
	if err := keychain.StoreAuthOptions(&comdirect.AuthOptions{Username: "user"}); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		issued time.Time
		want   string
	}{
		{time.Now(), statusActive},
		{time.Now().Add(-time.Hour), statusExpired},
	} {
		if err := storeSession(newSession("token", tt.issued)); err != nil {
			t.Fatal(err)
		}
		status, err := storedSessionStatus()
		if err != nil {
			t.Fatal(err)
		}
		if status.Status != tt.want || status.ExpiresAt == nil {
			t.Errorf("status = %+v, want %s", status, tt.want)
		}
	}
}
