package cmd

import (
	"errors"
	"strconv"
	"time"

	"github.com/spf13/cobra"
)

const defaultLimit = 20

// timeoutValue is a duration flag that also accepts a plain number of seconds.
type timeoutValue time.Duration

func (t *timeoutValue) Set(s string) error {
	d, err := time.ParseDuration(s)
	if seconds, atoiErr := strconv.Atoi(s); atoiErr == nil {
		d, err = time.Duration(seconds)*time.Second, nil
	}
	if err != nil {
		return errors.New("must be a duration like 30s or 1m")
	}
	if d <= 0 {
		return errors.New("must be positive")
	}
	*t = timeoutValue(d)
	return nil
}

func (t *timeoutValue) String() string { return time.Duration(*t).String() }

func (t *timeoutValue) Type() string { return "duration" }

func addAccountFlag(cmd *cobra.Command) {
	cmd.Flags().StringVarP(&accountFlag, "account", "a", "", "account ID, IBAN, display ID or a unique ending of them (env "+accountEnv+")")
}

func addDepotFlag(cmd *cobra.Command) {
	cmd.Flags().StringVarP(&depotFlag, "depot", "d", "", "depot ID, display ID or a unique ending of them (env "+depotEnv+")")
}

func addLimitFlags(cmd *cobra.Command) {
	cmd.Flags().IntVar(&limitFlag, "limit", defaultLimit, "maximum number of results")
	cmd.Flags().BoolVar(&allFlag, "all", false, "return all results")
	cmd.MarkFlagsMutuallyExclusive("limit", "all")
}

// resultLimit returns the value of the limit flags, or 0 for all results.
func resultLimit() (int, error) {
	if allFlag {
		return 0, nil
	}
	if limitFlag <= 0 {
		return 0, usageErrorf("invalid limit %d: must be a positive number", limitFlag)
	}
	return limitFlag, nil
}

// addLegacyPageFlags adds the flags that were replaced by --limit and --all.
func addLegacyPageFlags(cmd *cobra.Command) {
	cmd.Flags().IntVar(&indexFlag, "index", 0, "page index")
	cmd.Flags().IntVar(&countFlag, "count", defaultLimit, "page count")
	_ = cmd.Flags().MarkHidden("index")
	_ = cmd.Flags().MarkHidden("count")
}
