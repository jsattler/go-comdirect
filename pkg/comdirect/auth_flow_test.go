package comdirect

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"
	"time"
)

// statusResponse is a response to a login status poll.
type statusResponse struct {
	code   int
	status string
}

// fakeLoginServer simulates the comdirect login flow. statusResponses are returned in order
// when the login status is polled.
func fakeLoginServer(t *testing.T, statusResponses ...statusResponse) http.HandlerFunc {
	polls := 0
	return func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == OAuthTokenPath:
			if err := r.ParseForm(); err != nil {
				t.Error(err)
			}
			token := "primary-token"
			if r.PostForm.Get("grant_type") == SecondaryGrantType {
				token = "secondary-token"
			}
			writeJSON(t, w, AccessToken{AccessToken: token, ExpiresIn: 600})
		case r.Method == http.MethodGet && r.URL.Path == "/api/session/clients/user/v1/sessions":
			writeJSON(t, w, []session{{Identifier: "session-1"}})
		case r.Method == http.MethodPost && r.URL.Path == "/api/session/clients/user/v1/sessions/session-1/validate":
			w.Header().Set(OnceAuthenticationInfoHeaderKey, `{"id":"challenge-1","typ":"P_TAN_PUSH","link":{"href":"/api/auth/status"}}`)
			writeJSON(t, w, session{Identifier: "session-1"})
		case r.Method == http.MethodGet && r.URL.Path == "/api/auth/status":
			if polls >= len(statusResponses) {
				t.Errorf("unexpected status poll %d", polls+1)
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			res := statusResponses[polls]
			polls++
			w.WriteHeader(res.code)
			_, _ = fmt.Fprintf(w, `{"authenticationId":"challenge-1","status":%q}`, res.status)
		case r.Method == http.MethodPatch && r.URL.Path == "/api/session/clients/user/v1/sessions/session-1":
			if got := r.Header.Get(OnceAuthenticationInfoHeaderKey); got != `{"id":"challenge-1"}` {
				t.Errorf("unexpected once authentication info header %q", got)
			}
			writeJSON(t, w, session{Identifier: "session-1", SessionTanActive: true, Activated2FA: true})
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}
}

func useFastPolling(t *testing.T) {
	t.Helper()
	previous := authStatusPollInterval
	authStatusPollInterval = time.Millisecond
	t.Cleanup(func() { authStatusPollInterval = previous })
}

func TestAuthenticator_Authenticate(t *testing.T) {
	useFastPolling(t)
	authenticator := NewAuthenticator(&AuthOptions{Username: "user", Password: "pin"})
	authenticator.http = newTestServer(t, fakeLoginServer(t,
		statusResponse{http.StatusOK, "PENDING"},
		statusResponse{http.StatusOK, "AUTHENTICATED"},
	))

	auth, err := authenticator.Authenticate(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := auth.AccessToken().AccessToken; got != "secondary-token" {
		t.Errorf("expected the secondary token, got %q", got)
	}
	if auth.SessionID() == "" {
		t.Error("expected a session ID")
	}
}

func TestAuthenticator_Authenticate_StopsPollingOnErrorStatus(t *testing.T) {
	useFastPolling(t)
	authenticator := NewAuthenticator(&AuthOptions{Username: "user", Password: "pin"})
	authenticator.http = newTestServer(t, fakeLoginServer(t,
		statusResponse{http.StatusOK, "PENDING"},
		statusResponse{http.StatusUnprocessableEntity, ""},
	))

	_, err := authenticator.Authenticate(context.Background())
	var respErr *ResponseError
	if !errors.As(err, &respErr) || respErr.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("expected a 422 *ResponseError, got %v", err)
	}
}
