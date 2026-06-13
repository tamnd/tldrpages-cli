package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/tamnd/tldrpages-cli/tldrpages"
)

func (a *App) pageCmd() *cobra.Command {
	var platform string

	cmd := &cobra.Command{
		Use:   "page <name>",
		Short: "Show a tldr page for a command",
		Long: `Show a tldr page for a command.

Fetches the Markdown summary from the tldr-pages project and displays it.
The default output format is raw, which shows the Markdown directly.
Use -o table or -o json for structured output.`,
		Example: `  tldr page ls
  tldr page apt --platform linux
  tldr page git -o json`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]

			// Override output default to raw for page command when auto-detected
			if cmd.Flags().Changed("output") {
				// keep user's choice
			} else if a.output == string(FormatTable) || a.output == string(FormatJSONL) {
				// TTY detected as table or non-TTY as jsonl — for page command, raw is friendlier on TTY
				if isRawPreferred(a.output) {
					a.output = string(FormatRaw)
				}
			}

			platforms := tldrpages.KnownPlatforms
			if platform != "" {
				platforms = []string{platform}
			}

			page, err := a.client.FetchPage(cmd.Context(), name, platforms)
			if err != nil {
				return codeError(exitNoData, fmt.Errorf("page %q: %w", name, err))
			}

			if Format(a.output) == FormatRaw {
				// For raw format, print the markdown content directly
				r := NewRenderer(nil, FormatRaw, nil, false, "")
				_ = r
				return renderPageRaw(page)
			}
			return a.render(page)
		},
	}

	cmd.Flags().StringVarP(&platform, "platform", "p", "", "platform: common|linux|osx|windows|android|sunos")
	return cmd
}

// isRawPreferred returns true when the format is the TTY default (table),
// meaning we should use raw for page display.
func isRawPreferred(output string) bool {
	return output == string(FormatTable)
}

// renderPageRaw writes the page content to stdout as formatted Markdown.
func renderPageRaw(page *tldrpages.Page) error {
	_, _ = fmt.Print(page.Content)
	return nil
}
