package cmd

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/jsattler/go-comdirect/pkg/comdirect"
	"github.com/spf13/cobra"
	"github.com/zalando/go-keyring"
)

func TestExecuteExitCodes(t *testing.T) {
	keyring.MockInit()
	tests := []struct {
		args       string
		wantCode   int
		wantStderr string
	}{
		{"version", 0, ""},
		{"unknown", exitUsage, "unknown command"},
		{"account unknown", exitUsage, "unknown command"},
		{"account --unknown", exitUsage, "unknown flag"},
		{"account transaction", exitUsage, "requires at least 1 arg"},
		{"account transaction ID --since yesterday", exitUsage, "invalid date"},
		{"account -o xml", exitUsage, "unknown output format"},
		{"account --columns nope", exitUsage, "credit-limit"},
		{"account -o json --columns id", exitUsage, "can't be used"},
		{"account", exitLoginRequired, "comdirect auth login"},
		{"auth status", exitLoginRequired, "logged-out"},
		{"auth login --no-input", exitUsage, "--no-input"},
		{"logout", 0, "use 'comdirect auth logout' instead"},
		{"account -f csv", exitLoginRequired, "use --output instead"},
	}
	for _, tt := range tests {
		t.Run(tt.args, func(t *testing.T) {
			outputFlag, columnsFlag, sinceFlag, noInputFlag = formatTable, nil, "", false
			for _, c := range []*cobra.Command{accountCmd, transactionCmd} {
				if f := c.Flags().Lookup("columns"); f != nil {
					f.Changed = false
				}
			}
			var stdout, stderr bytes.Buffer
			rootCmd.SetArgs(strings.Fields(tt.args))
			rootCmd.SetOut(&stdout)
			rootCmd.SetErr(&stderr)
			t.Cleanup(func() {
				rootCmd.SetArgs(nil)
				rootCmd.SetOut(nil)
				rootCmd.SetErr(nil)
			})
			if got := Execute(); got != tt.wantCode {
				t.Errorf("exit code = %d, want %d (stderr: %s)", got, tt.wantCode, stderr.String())
			}
			// cobra prints deprecation warnings to the writer of SetOut if there is one.
			if output := stdout.String() + stderr.String(); !strings.Contains(output, tt.wantStderr) {
				t.Errorf("output %q doesn't contain %q", output, tt.wantStderr)
			}
		})
	}
}

func TestExitCode(t *testing.T) {
	tests := []struct {
		err  error
		want int
	}{
		{nil, 0},
		{errors.New("failed"), exitFailure},
		{context.DeadlineExceeded, exitFailure},
		{loginRequiredErrorf("renew: %w", context.Canceled), exitInterrupted},
		{fmt.Errorf("wrapped: %w", comdirect.ErrNotAuthenticated), exitLoginRequired},
		{&comdirect.ResponseError{StatusCode: 401}, exitLoginRequired},
		{&comdirect.ResponseError{StatusCode: 500}, exitFailure},
	}
	for _, tt := range tests {
		if got := exitCode(tt.err); got != tt.want {
			t.Errorf("exitCode(%v) = %d, want %d", tt.err, got, tt.want)
		}
	}
}

func TestPrinter(t *testing.T) {
	longName := "A remitter with a name of more than 30 characters"
	r := result[comdirect.AccountTransaction]{
		raw: map[string]int{"matches": 5},
		rows: []comdirect.AccountTransaction{{
			Remitter:       comdirect.AccountInformation{HolderName: longName},
			Amount:         comdirect.AmountValue{Value: "-12.5", Unit: "EUR"},
			RemittanceInfo: "a|b\nc",
		}},
		footer:  map[string]string{"amount": "+1.00"},
		caption: "1 out of 5",
	}
	tests := []struct {
		format, columns  string
		want, wantStderr string
	}{
		{formatTable, "remitter,amount", "REMITTER                         VALUE\nA remitter with a name of more  -12.50\n                                 +1.00\n", "1 out of 5\n"},
		{formatWide, "remitter", "REMITTER\n" + longName + "\n\n", "1 out of 5\n"},
		{formatCSV, "amount,remitter,info", "VALUE,REMITTER,INFO\n-12.50," + longName + ",\"a|b\nc\"\n", ""},
		{formatMarkdown, "info", "|  INFO  |\n|--------|\n| a\\|b c |\n|        |\n1 out of 5\n", ""},
		{formatJSON, "", "{\n  \"matches\": 5\n}\n", ""},
	}
	for _, tt := range tests {
		t.Run(tt.format, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			cmd := &cobra.Command{}
			cmd.SetOut(&stdout)
			cmd.SetErr(&stderr)
			cmd.Flags().StringSliceVar(&columnsFlag, "columns", nil, "")
			if tt.columns != "" {
				if err := cmd.Flags().Set("columns", tt.columns); err != nil {
					t.Fatal(err)
				}
			}
			outputFlag = tt.format
			t.Cleanup(func() { outputFlag, columnsFlag = formatTable, nil })

			p, err := newPrinter(cmd, transactionColumns)
			if err != nil {
				t.Fatal(err)
			}
			if err := p.print(r); err != nil {
				t.Fatal(err)
			}
			if got := stdout.String(); got != tt.want {
				t.Errorf("stdout:\n%q\nwant:\n%q", got, tt.want)
			}
			if got := stderr.String(); got != tt.wantStderr {
				t.Errorf("stderr = %q, want %q", got, tt.wantStderr)
			}
		})
	}
}
