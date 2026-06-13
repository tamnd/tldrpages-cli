package cli

import (
	"github.com/spf13/cobra"
	"github.com/tamnd/tldrpages-cli/tldrpages"
)

// Platform is a simple record for rendering platform names.
type Platform struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

func (a *App) platformsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "platforms",
		Short: "List available tldr-pages platforms",
		Long:  `List the platforms that tldr-pages supports.`,
		Example: `  tldr platforms
  tldr platforms -o json`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			var platforms []Platform
			for _, p := range tldrpages.KnownPlatforms {
				platforms = append(platforms, Platform{
					Name: p,
					URL:  tldrpages.DefaultBaseURL + "/pages/" + p,
				})
			}
			return a.render(platforms)
		},
	}
}
