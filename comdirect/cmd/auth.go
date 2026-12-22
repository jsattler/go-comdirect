package cmd

import (
	"errors"
	"fmt"
	"time"

	"github.com/jsattler/go-comdirect/comdirect/keychain"
	"github.com/spf13/cobra"
	"github.com/zalando/go-keyring"
)

const (
	statusActive    = "active"
	statusExpired   = "expired"
	statusLoggedOut = "logged-out"
)

type sessionStatus struct {
	Status    string     `json:"status"`
	ExpiresAt *time.Time `json:"expiresAt,omitempty"`
}

var (
	authStatusColumns = []column[sessionStatus]{
		{key: "status", header: "STATUS", value: func(s sessionStatus) string { return s.Status }},
		{key: "expires-at", header: "EXPIRES AT", value: func(s sessionStatus) string {
			if s.ExpiresAt == nil {
				return ""
			}
			return s.ExpiresAt.Format(time.RFC3339)
		}},
	}

	authCmd = &cobra.Command{
		Use:   "auth",
		Short: "manage the comdirect session",
	}

	authStatusCmd = &cobra.Command{
		Use:   "status",
		Short: "show the status of the stored session",
		Long: `Show the status of the stored session without contacting comdirect.

An expired session is renewed by the next command, which may need a photoTAN approval.
Exits with status 4 if you're logged out.`,
		Args: cobra.NoArgs,
		RunE: authStatus,
	}
)

func authStatus(cmd *cobra.Command, args []string) error {
	p, err := newPrinter(cmd, authStatusColumns)
	if err != nil {
		return err
	}
	status, err := storedSessionStatus()
	if err != nil {
		return err
	}
	if err := p.print(result[sessionStatus]{raw: status, rows: []sessionStatus{status}}); err != nil {
		return err
	}
	if status.Status == statusLoggedOut {
		return errNotLoggedIn
	}
	return nil
}

func storedSessionStatus() (sessionStatus, error) {
	if _, err := keychain.RetrieveAuthOptions(); errors.Is(err, keyring.ErrNotFound) {
		return sessionStatus{Status: statusLoggedOut}, nil
	} else if err != nil {
		return sessionStatus{}, fmt.Errorf("failed to read credentials: %w", err)
	}
	authentication, err := keychain.RetrieveAuthentication()
	if errors.Is(err, keyring.ErrNotFound) {
		return sessionStatus{Status: statusExpired}, nil
	}
	if err != nil {
		return sessionStatus{}, fmt.Errorf("failed to read session: %w", err)
	}
	expiresAt := authentication.ExpiresAt()
	status := sessionStatus{Status: statusActive, ExpiresAt: &expiresAt}
	if authentication.IsExpired() {
		status.Status = statusExpired
	}
	return status, nil
}
