package cmd

import (
	"os"
	"regexp"
	"slices"
	"strings"

	"github.com/jsattler/go-comdirect/pkg/comdirect"
	"github.com/spf13/cobra"
)

const (
	accountEnv = "COMDIRECT_ACCOUNT"
	depotEnv   = "COMDIRECT_DEPOT"

	minEndingLength = 4
)

var fullID = regexp.MustCompile(`^(?i:[0-9a-f]{32}|[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12})$`)

// target is something a command can act on, e.g. an account.
type target struct {
	id string
	// aliases are other values that identify the target, e.g. an IBAN.
	aliases []string
	label   string
}

// resolveAccount returns the ID of the account chosen by --account or its environment variable.
func resolveAccount(cmd *cobra.Command, client apiClient) (string, error) {
	return resolveFlag("account", accountFlag, accountEnv, func() ([]target, error) {
		balances, err := request(cmd, client.Balances)
		if err != nil {
			return nil, err
		}
		var targets []target
		for _, a := range balances.Values {
			targets = append(targets, target{
				id:      a.AccountId,
				aliases: []string{a.Account.Iban, a.Account.AccountDisplayID},
				label:   strings.TrimSpace(a.Account.AccountType.Text + "  " + a.Account.Iban),
			})
		}
		return targets, nil
	})
}

// resolveDepot returns the ID of the depot chosen by --depot or its environment variable.
func resolveDepot(cmd *cobra.Command, client apiClient) (string, error) {
	return resolveFlag("depot", depotFlag, depotEnv, func() ([]target, error) {
		depots, err := request(cmd, client.Depots)
		if err != nil {
			return nil, err
		}
		var targets []target
		for _, d := range depots.Values {
			targets = append(targets, target{
				id:      d.DepotId,
				aliases: []string{d.DepotDisplayId},
				label:   strings.TrimSpace(d.DepotDisplayId + "  " + d.HolderName),
			})
		}
		return targets, nil
	})
}

func resolveFlag(kind, value, env string, list func() ([]target, error)) (string, error) {
	if value == "" {
		value = os.Getenv(env)
	}
	if fullID.MatchString(value) {
		return value, nil
	}
	targets, err := list()
	if err != nil {
		return "", err
	}
	if value != "" {
		return resolveTarget(kind, value, targets)
	}
	switch len(targets) {
	case 0:
		return "", targetErrorf("no %s found", kind)
	case 1:
		return targets[0].id, nil
	default:
		return "", targetErrorf("there is more than one %s, choose one with --%s:\n%s", kind, kind, formatTargets(targets))
	}
}

// resolveTarget returns the ID of the target that matches value. Full IDs win over aliases, and
// both win over endings.
func resolveTarget(kind, value string, targets []target) (string, error) {
	value = normalizeTarget(value)
	matchers := []func(target) bool{
		func(t target) bool { return normalizeTarget(t.id) == value },
		func(t target) bool {
			return slices.ContainsFunc(t.aliases, func(a string) bool { return normalizeTarget(a) == value })
		},
		func(t target) bool {
			return len(value) >= minEndingLength &&
				slices.ContainsFunc(append([]string{t.id}, t.aliases...), func(a string) bool {
					return strings.HasSuffix(normalizeTarget(a), value)
				})
		},
	}
	if value != "" {
		for _, matches := range matchers {
			var found []target
			for _, t := range targets {
				if matches(t) {
					found = append(found, t)
				}
			}
			if len(found) == 1 {
				return found[0].id, nil
			}
			if len(found) > 1 {
				return "", targetErrorf("%s %q is ambiguous:\n%s", kind, value, formatTargets(found))
			}
		}
	}
	return "", targetErrorf("%s %q not found", kind, value)
}

func normalizeTarget(s string) string {
	return strings.ToLower(strings.ReplaceAll(s, " ", ""))
}

func formatTargets(targets []target) string {
	lines := make([]string, len(targets))
	for i, t := range targets {
		lines[i] = strings.TrimRight("  "+t.id+"  "+t.label, " ")
	}
	return strings.Join(lines, "\n")
}

func documentTargets(documents []comdirect.Document) []target {
	targets := make([]target, len(documents))
	for i, d := range documents {
		targets[i] = target{id: d.DocumentID, label: d.DateCreation + "  " + d.Name}
	}
	return targets
}

var _ apiClient = (*comdirect.Client)(nil)
