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

func newLoginCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "login",
		Short: "log in to comdirect",
		Long: `Log in to comdirect and approve the login in the photoTAN app.

Credentials are read from the environment variables COMDIRECT_USERNAME, COMDIRECT_PASSWORD,
COMDIRECT_CLIENT_ID and COMDIRECT_CLIENT_SECRET. Missing ones are read from stdin in this order,
one per line.`,
		Args: cobra.NoArgs,
		RunE: login,
	}
	cmd.Flags().StringVarP(&usernameFlag, "username", "u", "", "comdirect username")
	cmd.Flags().StringVarP(&clientIDFlag, "id", "i", "", "comdirect client ID")
	return cmd
}

// newLegacyLoginCmd also accepts secrets as flags, which are visible in the shell history.
func newLegacyLoginCmd() *cobra.Command {
	cmd := newLoginCmd()
	cmd.Flags().StringVarP(&passwordFlag, "password", "p", "", "comdirect password (PIN)")
	cmd.Flags().StringVarP(&clientSecretFlag, "secret", "s", "", "comdirect client secret")
	return cmd
}

func login(cmd *cobra.Command, args []string) error {
	if noInputFlag {
		return usageErrorf("login needs a photoTAN approval and can't be used with --no-input")
	}

	stdin := bufio.NewScanner(os.Stdin)
	for _, credential := range []struct {
		label  string
		env    string
		value  *string
		secret bool
	}{
		{"Username", "COMDIRECT_USERNAME", &usernameFlag, false},
		{"Password", "COMDIRECT_PASSWORD", &passwordFlag, true},
		{"Client ID", "COMDIRECT_CLIENT_ID", &clientIDFlag, false},
		{"Client Secret", "COMDIRECT_CLIENT_SECRET", &clientSecretFlag, true},
	} {
		if *credential.value == "" {
			*credential.value = os.Getenv(credential.env)
		}
		if *credential.value != "" {
			continue
		}
		read := func() (string, error) { return readLine(stdin) }
		if credential.secret && term.IsTerminal(int(os.Stdin.Fd())) {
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

	authenticator := comdirect.NewAuthenticator(options)
	ctx, cancel := context.WithTimeout(cmd.Context(), loginTimeoutFlag)
	defer cancel()

	fmt.Fprintln(cmd.ErrOrStderr(), "Open your comdirect photoTAN app to complete the login")

	authentication, err := authenticator.Authenticate(ctx)
	if err != nil {
		return fmt.Errorf("login failed: %w", err)
	}

	// Only store credentials that work, as they are reused to renew the session.
	if err := keychain.StoreAuthOptions(options); err != nil {
		return fmt.Errorf("failed to store credentials: %w", err)
	}
	if err := keychain.StoreAuthentication(authentication); err != nil {
		return fmt.Errorf("failed to store session: %w", err)
	}

	fmt.Fprintf(cmd.ErrOrStderr(), "Successfully logged in - the session expires in %s (%s)\n",
		time.Until(authentication.ExpiresAt()).Round(time.Second), authentication.ExpiresAt().Format(time.RFC3339))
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
