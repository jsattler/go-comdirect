package cmd

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jsattler/go-comdirect/comdirect/keychain"
	"github.com/jsattler/go-comdirect/pkg/comdirect"
	"github.com/spf13/cobra"
	"github.com/zalando/go-keyring"
)

var errNotLoggedIn = loginRequiredErrorf("you're not logged in, please use 'comdirect auth login' to log in")

// sessionClient is the part of comdirect.Client that is needed to renew a session.
type sessionClient interface {
	SetAuthentication(*comdirect.Authentication) error
	Refresh(context.Context) (*comdirect.Authentication, error)
	Authenticate(context.Context) (*comdirect.Authentication, error)
}

// initClient returns a client with an active session, which is renewed if necessary.
func initClient(cmd *cobra.Command) (*comdirect.Client, error) {
	authentication, err := keychain.RetrieveAuthentication()
	if err == nil && !authentication.IsExpired() {
		return comdirect.NewWithAuthentication(authentication), nil
	}

	authOptions, err := keychain.RetrieveAuthOptions()
	if errors.Is(err, keyring.ErrNotFound) {
		return nil, errNotLoggedIn
	}
	if err != nil {
		return nil, fmt.Errorf("failed to read credentials: %w", err)
	}
	client := comdirect.NewWithAuthOptions(authOptions)
	if err := renewSession(cmd, client, authentication); err != nil {
		return nil, err
	}
	return client, nil
}

// renewSession refreshes the expired authentication. If there is none or comdirect rejects its
// refresh token, it starts a new login, which needs a photoTAN approval.
func renewSession(cmd *cobra.Command, client sessionClient, expired *comdirect.Authentication) error {
	if expired != nil && expired.AccessToken().RefreshToken != "" {
		refreshed, err := refreshSession(cmd, client, expired)
		if err == nil {
			return storeSession(refreshed)
		}
		if !isRejected(err) {
			return fmt.Errorf("failed to refresh the session: %w", err)
		}
	}

	if noInputFlag {
		return loginRequiredErrorf("your session expired, please use 'comdirect auth login' to log in")
	}

	fmt.Fprintln(cmd.ErrOrStderr(), "Your session expired. Please open the comdirect photoTAN app to validate a new session.")
	ctx, cancel := context.WithTimeout(cmd.Context(), loginTimeoutFlag)
	defer cancel()
	authentication, err := client.Authenticate(ctx)
	if err != nil {
		return loginRequiredErrorf("failed to renew the session: %w", err)
	}
	return storeSession(authentication)
}

func refreshSession(cmd *cobra.Command, client sessionClient, expired *comdirect.Authentication) (*comdirect.Authentication, error) {
	if err := client.SetAuthentication(expired); err != nil {
		return nil, err
	}
	ctx, cancel := contextWithTimeout(cmd)
	defer cancel()
	return client.Refresh(ctx)
}

// isRejected reports whether comdirect rejected the refresh token, unlike e.g. a network error.
func isRejected(err error) bool {
	var responseErr *comdirect.ResponseError
	return errors.As(err, &responseErr) &&
		(responseErr.StatusCode == http.StatusBadRequest || responseErr.StatusCode == http.StatusUnauthorized)
}

func storeSession(authentication *comdirect.Authentication) error {
	if err := keychain.StoreAuthentication(authentication); err != nil {
		return fmt.Errorf("failed to store session: %w", err)
	}
	return nil
}
