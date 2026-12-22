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
	timeoutFlag      = timeoutValue(30 * time.Second)
	loginTimeoutFlag time.Duration
	noInputFlag      bool
	outputFlag       string
	columnsFlag      []string
	indexFlag        int
	countFlag        int
	limitFlag        int
	allFlag          bool
	accountFlag      string
	depotFlag        string
	positionFlag     string
	documentFlag     []string
	sinceFlag        string
	untilFlag        string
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
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			// cobra validates these later, when errors no longer count as invalid usage.
			if err := cmd.ValidateRequiredFlags(); err != nil {
				return err
			}
			if err := cmd.ValidateFlagGroups(); err != nil {
				return err
			}
			commandStarted = true
			return nil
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
	_ = documentCmd.Flags().MarkHidden("folder")
	_ = documentCmd.Flags().MarkHidden("download")
	addLegacyPageFlags(documentCmd)

	addLimitFlags(documentListCmd)

	documentDownloadCmd.Flags().StringSliceVar(&documentFlag, "document", nil, "document ID or a unique ending of it, can be repeated")
	documentDownloadCmd.Flags().BoolVar(&allFlag, "all", false, "download all documents")
	documentDownloadCmd.Flags().StringVar(&folderFlag, "dir", "", "existing directory to save the documents (default current directory)")
	documentDownloadCmd.MarkFlagsOneRequired("document", "all")
	documentDownloadCmd.MarkFlagsMutuallyExclusive("document", "all")

	transactionCmd.Flags().StringVar(&sinceFlag, "since", "", "date of the earliest transaction in the form YYYY-MM-DD")
	addLegacyPageFlags(transactionCmd)

	addAccountFlag(accountGetCmd)
	addAccountFlag(accountTransactionListCmd)
	addLimitFlags(accountTransactionListCmd)
	accountTransactionListCmd.Flags().StringVar(&sinceFlag, "since", "", "earliest booking date in the form YYYY-MM-DD")
	accountTransactionListCmd.Flags().StringVar(&untilFlag, "until", "", "latest booking date in the form YYYY-MM-DD")

	addDepotFlag(depotPositionListCmd)
	addDepotFlag(depotPositionGetCmd)
	depotPositionGetCmd.Flags().StringVar(&positionFlag, "position", "", "position ID")
	_ = depotPositionGetCmd.MarkFlagRequired("position")

	rootCmd.PersistentFlags().StringVarP(&outputFlag, "output", "o", formatTable, "output format ("+strings.Join(formats, ", ")+")")
	rootCmd.PersistentFlags().StringVarP(&outputFlag, "format", "f", formatTable, "output format")
	_ = rootCmd.PersistentFlags().MarkDeprecated("format", "use --output instead")
	rootCmd.PersistentFlags().StringSliceVar(&columnsFlag, "columns", nil, "comma-separated columns to print, an unknown name lists the available ones")
	rootCmd.PersistentFlags().VarP(&timeoutFlag, "timeout", "t", "timeout of a request")
	rootCmd.PersistentFlags().DurationVar(&loginTimeoutFlag, "login-timeout", 2*time.Minute, "how long to wait for the photoTAN approval")
	rootCmd.PersistentFlags().BoolVar(&noInputFlag, "no-input", false, "fail instead of asking for input or a photoTAN approval")
	rootCmd.PersistentFlags().StringVar(&excludeFlag, "exclude", "", "exclude field from response")
	_ = rootCmd.PersistentFlags().MarkDeprecated("exclude", "it has no effect")

	rootCmd.AddCommand(documentCmd)
	rootCmd.AddCommand(depotCmd)
	rootCmd.AddCommand(accountCmd)
	rootCmd.AddCommand(authCmd)
	rootCmd.AddCommand(deprecated(newLegacyLoginCmd(), "use 'comdirect auth login' instead"))
	rootCmd.AddCommand(deprecated(newLogoutCmd(), "use 'comdirect auth logout' instead"))
	rootCmd.AddCommand(reportCmd)
	rootCmd.AddCommand(versionCmd)
	rootCmd.AddCommand(accountTransactionCmd)
	rootCmd.AddCommand(depotPositionCmd)

	authCmd.AddCommand(newLoginCmd())
	authCmd.AddCommand(newLogoutCmd())
	authCmd.AddCommand(authStatusCmd)

	accountCmd.AddCommand(accountListCmd)
	accountCmd.AddCommand(accountGetCmd)
	accountCmd.AddCommand(balanceCmd)
	accountCmd.AddCommand(transactionCmd)

	accountTransactionCmd.AddCommand(accountTransactionListCmd)

	depotCmd.AddCommand(depotListCmd)
	depotCmd.AddCommand(positionCmd)

	depotPositionCmd.AddCommand(depotPositionListCmd)
	depotPositionCmd.AddCommand(depotPositionGetCmd)

	documentCmd.AddCommand(documentListCmd)
	documentCmd.AddCommand(documentDownloadCmd)

	reportCmd.AddCommand(reportListCmd)
}

// newNounCmd returns a command that only groups its subcommands.
func newNounCmd(name, short string, aliases ...string) *cobra.Command {
	return &cobra.Command{
		Use:     name,
		Aliases: aliases,
		Short:   short,
		// Without Args and RunE, cobra shows the help for unknown subcommands and succeeds.
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error { return cmd.Help() },
	}
}

// warnDeprecated is used for commands that will stay, but only to group their subcommands.
func warnDeprecated(cmd *cobra.Command, replacement string) {
	fmt.Fprintf(cmd.ErrOrStderr(), "Running %q is deprecated, use '%s' instead\n", cmd.CommandPath(), replacement)
}

func deprecated(cmd *cobra.Command, message string) *cobra.Command {
	cmd.Deprecated = message
	return cmd
}

func contextWithTimeout(cmd *cobra.Command) (context.Context, context.CancelFunc) {
	return context.WithTimeout(cmd.Context(), time.Duration(timeoutFlag))
}

func formatAmountValue(av comdirect.AmountValue) string {
	value, err := strconv.ParseFloat(av.Value, 64)
	if err != nil {
		return ""
	}

	return fmt.Sprintf("%+5.2f", value)
}
