package cmd

import (
	"context"
	"errors"
	"fmt"

	"github.com/jsattler/go-comdirect/comdirect/keychain"
	"github.com/jsattler/go-comdirect/pkg/comdirect"
	"github.com/spf13/cobra"
)

func newLogoutCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "logout",
		Short: "revoke the session and delete the stored credentials",
		Args:  cobra.NoArgs,
		RunE:  logout,
	}
}

// revokeSession is replaced in tests.
var revokeSession = func(ctx context.Context, authentication *comdirect.Authentication) error {
	client := comdirect.NewWithAuthOptions(&comdirect.AuthOptions{})
	if err := client.SetAuthentication(authentication); err != nil {
		return err
	}
	return client.Revoke(ctx)
}

func logout(cmd *cobra.Command, args []string) error {
	authentication, err := keychain.RetrieveAuthentication()
	if err == nil && !authentication.IsExpired() {
		ctx, cancel := contextWithTimeout(cmd)
		defer cancel()
		if err := revokeSession(ctx, authentication); err != nil {
			fmt.Fprintln(cmd.ErrOrStderr(), "Warning: the session is only deleted locally:", err)
		}
	}

	if err := errors.Join(keychain.DeleteAuthentication(), keychain.DeleteAuthOptions()); err != nil {
		return err
	}
	fmt.Fprintln(cmd.ErrOrStderr(), "Successfully logged out")
	return nil
}
