package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/jsattler/go-comdirect/comdirect/keychain"
	"github.com/jsattler/go-comdirect/pkg/comdirect"
	"github.com/spf13/cobra"
	"github.com/zalando/go-keyring"
)

var (
	folderFlag       string
	excludeFlag      string
	timeoutFlag      int
	outputFlag       string
	columnsFlag      []string
	indexFlag        string
	countFlag        string
	sinceFlag        string
	downloadFlag     bool
	usernameFlag     string
	passwordFlag     string
	clientIDFlag     string
	clientSecretFlag string

	rootCmd = &cobra.Command{
		Use:           "comdirect",
		Short:         "comdirect is a CLI tool to interact with the comdirect REST API",
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRun: func(cmd *cobra.Command, args []string) {
			commandStarted = true
		},
	}

	// commandStarted is set once cobra has accepted the command, its flags and arguments.
	commandStarted bool
)

// Execute runs the CLI, prints errors to stderr and returns the exit code.
func Execute() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	commandStarted = false
	cmd, err := rootCmd.ExecuteContextC(ctx)
	if err == nil {
		return 0
	}
	if !commandStarted {
		err = &exitError{code: exitUsage, err: err}
	}
	code := exitCode(err)
	if code == exitInterrupted {
		return code
	}
	fmt.Fprintln(cmd.ErrOrStderr(), "Error:", err)
	if code == exitUsage {
		fmt.Fprintf(cmd.ErrOrStderr(), "Run '%s --help' for usage.\n", cmd.CommandPath())
	}
	return code
}

func init() {

	loginCmd.Flags().StringVarP(&passwordFlag, "password", "p", "", "comdirect password (PIN)")
	loginCmd.Flags().StringVarP(&usernameFlag, "username", "u", "", "comdirect username")
	loginCmd.Flags().StringVarP(&clientSecretFlag, "secret", "s", "", "comdirect client secret")
	loginCmd.Flags().StringVarP(&clientIDFlag, "id", "i", "", "comdirect client ID")

	documentCmd.Flags().StringVar(&folderFlag, "folder", "", "folder to save downloads")
	documentCmd.Flags().BoolVar(&downloadFlag, "download", false, "whether to download documents")

	transactionCmd.PersistentFlags().StringVar(&sinceFlag, "since", "", "Date of the earliest transaction date to retrieve in the form YYYY-MM-DD")

	rootCmd.PersistentFlags().StringVar(&indexFlag, "index", "0", "page index")
	rootCmd.PersistentFlags().StringVar(&countFlag, "count", "20", "page count")
	rootCmd.PersistentFlags().StringVarP(&outputFlag, "output", "o", formatTable, "output format ("+strings.Join(formats, ", ")+")")
	rootCmd.PersistentFlags().StringVarP(&outputFlag, "format", "f", formatTable, "output format")
	_ = rootCmd.PersistentFlags().MarkDeprecated("format", "use --output instead")
	rootCmd.PersistentFlags().StringSliceVar(&columnsFlag, "columns", nil, "comma-separated columns to print, an unknown name lists the available ones")
	rootCmd.PersistentFlags().IntVarP(&timeoutFlag, "timeout", "t", 30, "timeout in seconds to validate session TAN (default 30sec)")
	rootCmd.PersistentFlags().StringVar(&excludeFlag, "exclude", "", "exclude field from response")

	rootCmd.AddCommand(documentCmd)
	rootCmd.AddCommand(depotCmd)
	rootCmd.AddCommand(accountCmd)
	rootCmd.AddCommand(loginCmd)
	rootCmd.AddCommand(logoutCmd)
	rootCmd.AddCommand(reportCmd)
	rootCmd.AddCommand(versionCmd)

	accountCmd.AddCommand(balanceCmd)
	accountCmd.AddCommand(transactionCmd)

	depotCmd.AddCommand(positionCmd)
}

func contextWithTimeout(cmd *cobra.Command) (context.Context, context.CancelFunc) {
	return context.WithTimeout(cmd.Context(), time.Duration(timeoutFlag)*time.Second)
}

func formatAmountValue(av comdirect.AmountValue) string {
	value, err := strconv.ParseFloat(av.Value, 64)
	if err != nil {
		return ""
	}

	return fmt.Sprintf("%+5.2f", value)
}

func initClient(cmd *cobra.Command) (*comdirect.Client, error) {
	authentication, err := keychain.RetrieveAuthentication()
	if err == nil && !authentication.IsExpired() {
		return comdirect.NewWithAuthentication(authentication), nil
	}

	// The session is expired, and we need to create a new session TAN
	authOptions, err := keychain.RetrieveAuthOptions()
	if errors.Is(err, keyring.ErrNotFound) {
		return nil, loginRequiredErrorf("you're not logged in, please use 'comdirect login' to log in")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to read credentials: %w", err)
	}
	fmt.Fprintln(cmd.ErrOrStderr(), "Your session expired. Please open the comdirect photoTAN app to validate a new session.")
	client := comdirect.NewWithAuthOptions(authOptions)
	ctx, cancel := context.WithTimeout(cmd.Context(), 20*time.Second)
	defer cancel()
	keychain.DeleteAuthentication()
	authentication, err = client.Authenticate(ctx)
	if err != nil {
		return nil, loginRequiredErrorf("failed to renew the session: %w", err)
	}
	if err := keychain.StoreAuthentication(authentication); err != nil {
		return nil, fmt.Errorf("failed to store session: %w", err)
	}
	return client, nil
}
