package cli

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"
)

func newProspectsBatchFindCmd(flags *rootFlags) *cobra.Command {
	var inputFile string

	cmd := &cobra.Command{
		Use:   "prospects-batch-find",
		Short: "Check which LinkedIn URLs from a file are already in your Extrovert account",
		Long: `Reads LinkedIn profile URLs from a text file (one per line) and looks
each one up via the Extrovert API. Returns a table or JSON array showing
which URLs were found and their current status.

Use this before importing to avoid adding duplicates.`,
		Example: strings.Trim(`
  xcli prospects-batch-find --file new-leads.txt
  xcli prospects-batch-find --file new-leads.txt --json --select linkedinUrl,status
  xcli prospects-batch-find --file leads.txt --dry-run`, "\n"),
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			if inputFile == "" {
				return usageErr(fmt.Errorf("--file is required"))
			}

			urls, err := readURLsFromFileSimple(inputFile)
			if err != nil {
				return fmt.Errorf("reading file: %w", err)
			}
			if len(urls) == 0 {
				fmt.Fprintln(os.Stderr, "No LinkedIn URLs found in file.")
				return nil
			}

			c, err := flags.newClient()
			if err != nil {
				return err
			}

			type result struct {
				URL    string         `json:"url"`
				Found  bool           `json:"found"`
				Data   map[string]any `json:"data,omitempty"`
				Error  string         `json:"error,omitempty"`
			}

			results := make([]result, 0, len(urls))
			fmt.Fprintf(os.Stderr, "Looking up %d URL(s)...\n", len(urls))

			for i, u := range urls {
				data, err := c.Get("/client/v2/prospects/find-by-linkedin-url", map[string]string{"url": u})
				r := result{URL: u}
				if err != nil {
					r.Found = false
					r.Error = err.Error()
				} else {
					var parsed map[string]any
					if json.Unmarshal(data, &parsed) == nil && len(parsed) > 0 {
						r.Found = true
						r.Data = parsed
					} else {
						r.Found = false
					}
				}
				results = append(results, r)
				if (i+1)%10 == 0 {
					fmt.Fprintf(os.Stderr, "  %d/%d done\n", i+1, len(urls))
				}
			}

			if flags.asJSON || !isTerminal(cmd.OutOrStdout()) {
				return printJSONFiltered(cmd.OutOrStdout(), results, flags)
			}

			w := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
			fmt.Fprintln(w, "URL\tFOUND\tSTATUS\tID")
			fmt.Fprintln(w, "---\t-----\t------\t--")
			found := 0
			for _, r := range results {
				status, id := "-", "-"
				if r.Found {
					found++
					status = strField(r.Data, "status", "-")
					id = strField(r.Data, "id", "-")
				}
				fmt.Fprintf(w, "%s\t%v\t%s\t%s\n",
					truncate(r.URL, 50), r.Found, status, truncate(id, 36))
			}
			w.Flush()
			fmt.Fprintf(cmd.OutOrStdout(), "\n%d/%d found in Extrovert\n", found, len(results))
			return nil
		},
	}

	cmd.Flags().StringVar(&inputFile, "file", "", "Path to text file with one LinkedIn URL per line (required)")
	return cmd
}

// readURLsFromFileSimple reads lines from a plain text file, returning LinkedIn URLs.
func readURLsFromFileSimple(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var urls []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		u := strings.TrimSpace(scanner.Text())
		if u != "" && !strings.HasPrefix(u, "#") {
			urls = append(urls, u)
		}
	}
	return urls, scanner.Err()
}
