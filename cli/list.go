package cli

import (
	"strings"

	"github.com/spf13/cobra"
	"github.com/tamnd/tldrpages-cli/tldrpages"
)

func (a *App) listCmd() *cobra.Command {
	var platform string

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List available tldr pages",
		Long: `List available tldr pages, optionally filtered by platform.

Fetches the tldr-pages index and lists all commands.`,
		Example: `  tldr list
  tldr list --platform linux
  tldr list --platform osx --limit 20
  tldr list -o json`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			limit := a.effectiveLimit(50)

			cmds, err := a.client.FetchIndex(cmd.Context())
			if err != nil {
				return codeError(exitError, err)
			}

			var results []tldrpages.Command
			for _, c := range cmds {
				if platform != "" {
					// filter: platform must appear in the command's platforms list
					platforms := strings.Split(c.Platforms, ",")
					found := false
					for _, p := range platforms {
						if strings.EqualFold(strings.TrimSpace(p), platform) {
							found = true
							break
						}
					}
					if !found {
						continue
					}
				}
				results = append(results, c)
				if len(results) >= limit {
					break
				}
			}

			return a.renderOrEmpty(results, len(results))
		},
	}

	cmd.Flags().StringVarP(&platform, "platform", "p", "", "filter by platform: common|linux|osx|windows|android|sunos")
	return cmd
}
