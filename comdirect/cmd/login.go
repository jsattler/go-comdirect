package cmd

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/jsattler/go-comdirect/comdirect/keychain"
	"github.com/jsattler/go-comdirect/pkg/comdirect"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

var (
	loginCmd = &cobra.Command{
		Use:   "login",
		Short: "log in to comdirect",
		RunE:  login,
	}
)

func login(cmd *cobra.Command, args []string) error {
	stdin := bufio.NewScanner(os.Stdin)
	for _, credential := range []struct {
		label  string
		value  *string
		secret bool
	}{
		{"Username", &usernameFlag, false},
		{"Password", &passwordFlag, true},
		{"Client ID", &clientIDFlag, false},
		{"Client Secret", &clientSecretFlag, true},
	} {
		if *credential.value != "" {
			continue
		}
		read := func() (string, error) { return readLine(stdin) }
		if credential.secret {
			read = readSecret
		}
		value, err := prompt(cmd.Context(), cmd.ErrOrStderr(), credential.label, read)
		if err != nil {
			return fmt.Errorf("failed to read %s: %w", credential.label, err)
		}
		if value == "" {
			return usageErrorf("%s must not be empty", credential.label)
		}
		*credential.value = value
	}

	options := &comdirect.AuthOptions{
		Username:     usernameFlag,
		Password:     passwordFlag,
		ClientId:     clientIDFlag,
		ClientSecret: clientSecretFlag,
	}

	if err := keychain.StoreAuthOptions(options); err != nil {
		return fmt.Errorf("failed to store credentials: %w", err)
	}

	authenticator := comdirect.NewAuthenticator(options)
	ctx, cancel := contextWithTimeout(cmd)
	defer cancel()

	fmt.Fprintln(cmd.ErrOrStderr(), "Open your comdirect photoTAN app to complete the login")

	authentication, err := authenticator.Authenticate(ctx)
	if err != nil {
		return fmt.Errorf("login failed: %w", err)
	}

	if err := keychain.StoreAuthentication(authentication); err != nil {
		return fmt.Errorf("failed to store session: %w", err)
	}

	fmt.Fprintf(cmd.ErrOrStderr(), "Successfully logged in - the session will expire in 10 minutes (%s)\n",
		authentication.ExpiresAt().Format(time.RFC3339))
	return nil
}

// prompt prints the label and waits for read. Reading from stdin can't be canceled, so it runs
// in the background to return as soon as ctx is done.
func prompt(ctx context.Context, w io.Writer, label string, read func() (string, error)) (string, error) {
	// An interrupted password prompt would otherwise leave the terminal without echo.
	fd := int(os.Stdin.Fd())
	if state, err := term.GetState(fd); err == nil {
		defer func() { _ = term.Restore(fd, state) }()
	}

	type input struct {
		value string
		err   error
	}
	done := make(chan input, 1)
	fmt.Fprintf(w, "%s: ", label)
	go func() {
		value, err := read()
		done <- input{value, err}
	}()
	select {
	case in := <-done:
		return in.value, in.err
	case <-ctx.Done():
		fmt.Fprintln(w)
		return "", ctx.Err()
	}
}

func readLine(scanner *bufio.Scanner) (string, error) {
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return "", err
		}
		return "", io.ErrUnexpectedEOF
	}
	return scanner.Text(), nil
}

func readSecret() (string, error) {
	secret, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr)
	return string(secret), err
}
