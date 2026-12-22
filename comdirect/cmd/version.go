package cmd

import (
	"fmt"
	"runtime/debug"

	"github.com/spf13/cobra"
)

// version can be set at build time with -ldflags "-X github.com/jsattler/go-comdirect/comdirect/cmd.version=v1.2.3".
var version string

var (
	versionCmd = &cobra.Command{
		Use:   "version",
		Short: "print the version of the comdirect CLI tool",
		Args:  cobra.NoArgs,
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Fprintln(cmd.OutOrStdout(), "comdirect CLI", buildVersion())
		},
	}
)

func buildVersion() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}
