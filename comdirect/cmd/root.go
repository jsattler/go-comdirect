package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/jsattler/go-comdirect/pkg/comdirect"
	"github.com/spf13/cobra"
)

var (
	folderFlag       string
	excludeFlag      string
	timeoutFlag      int
	loginTimeoutFlag time.Duration
	noInputFlag      bool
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

	documentCmd.Flags().StringVar(&folderFlag, "folder", "", "folder to save downloads")
	documentCmd.Flags().BoolVar(&downloadFlag, "download", false, "whether to download documents")

	transactionCmd.PersistentFlags().StringVar(&sinceFlag, "since", "", "Date of the earliest transaction date to retrieve in the form YYYY-MM-DD")

	rootCmd.PersistentFlags().StringVar(&indexFlag, "index", "0", "page index")
	rootCmd.PersistentFlags().StringVar(&countFlag, "count", "20", "page count")
	rootCmd.PersistentFlags().StringVarP(&outputFlag, "output", "o", formatTable, "output format ("+strings.Join(formats, ", ")+")")
	rootCmd.PersistentFlags().StringVarP(&outputFlag, "format", "f", formatTable, "output format")
	_ = rootCmd.PersistentFlags().MarkDeprecated("format", "use --output instead")
	rootCmd.PersistentFlags().StringSliceVar(&columnsFlag, "columns", nil, "comma-separated columns to print, an unknown name lists the available ones")
	rootCmd.PersistentFlags().IntVarP(&timeoutFlag, "timeout", "t", 30, "timeout in seconds for requests")
	rootCmd.PersistentFlags().DurationVar(&loginTimeoutFlag, "login-timeout", 2*time.Minute, "how long to wait for the photoTAN approval")
	rootCmd.PersistentFlags().BoolVar(&noInputFlag, "no-input", false, "fail instead of asking for input or a photoTAN approval")
	rootCmd.PersistentFlags().StringVar(&excludeFlag, "exclude", "", "exclude field from response")

	rootCmd.AddCommand(documentCmd)
	rootCmd.AddCommand(depotCmd)
	rootCmd.AddCommand(accountCmd)
	rootCmd.AddCommand(authCmd)
	rootCmd.AddCommand(deprecated(newLoginCmd(), "use 'comdirect auth login' instead"))
	rootCmd.AddCommand(deprecated(newLogoutCmd(), "use 'comdirect auth logout' instead"))
	rootCmd.AddCommand(reportCmd)
	rootCmd.AddCommand(versionCmd)

	authCmd.AddCommand(newLoginCmd())
	authCmd.AddCommand(newLogoutCmd())
	authCmd.AddCommand(authStatusCmd)

	accountCmd.AddCommand(balanceCmd)
	accountCmd.AddCommand(transactionCmd)

	depotCmd.AddCommand(positionCmd)
}

func deprecated(cmd *cobra.Command, message string) *cobra.Command {
	cmd.Deprecated = message
	return cmd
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
