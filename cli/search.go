package cli

import (
	"strings"

	"github.com/spf13/cobra"
)

func (a *App) searchCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "search <query>",
		Short: "Search tldr pages by command name",
		Long: `Search tldr pages by command name.

Fetches the tldr-pages index and filters commands whose name contains
the query string (case-insensitive).`,
		Example: `  tldr search git
  tldr search git --limit 10
  tldr search tar -o json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			query := strings.ToLower(args[0])
			limit := a.effectiveLimit(20)

			cmds, err := a.client.FetchIndex(cmd.Context())
			if err != nil {
				return codeError(exitError, err)
			}

			var results []any
			for _, c := range cmds {
				if strings.Contains(strings.ToLower(c.Name), query) {
					results = append(results, c)
					if len(results) >= limit {
						break
					}
				}
			}

			return a.renderOrEmpty(sliceOf(results), len(results))
		},
	}

	return cmd
}

// sliceOf converts []any back to a typed slice for rendering.
// We keep it simple by re-using the any slice — Render handles it.
func sliceOf(items []any) []any {
	return items
}
