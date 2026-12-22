package cmd

import (
	"fmt"
	"github.com/jsattler/go-comdirect/comdirect/keychain"
	"github.com/spf13/cobra"
)

var (
	logoutCmd = &cobra.Command{
		Use:   "logout",
		Short: "log out of comdirect",
		RunE:  logout,
	}
)

func logout(cmd *cobra.Command, args []string) error {
	keychain.DeleteAuthentication()
	keychain.DeleteAuthOptions()
	fmt.Fprintln(cmd.ErrOrStderr(), "Successfully logged out")
	return nil
}
