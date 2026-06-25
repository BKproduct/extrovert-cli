package cli

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

func newProspectListImportCmd(flags *rootFlags) *cobra.Command {
	var listID string
	var campaignID string
	var inputFile string
	var batchSize int
	var moveOwn bool
	var deleteInactive bool

	cmd := &cobra.Command{
		Use:   "prospect-list-import",
		Short: "Bulk-add LinkedIn URLs from a CSV or text file to a prospect list",
		Long: `Reads LinkedIn profile URLs from a file (one per line, or from a
linkedin_url column in CSV) and adds them to an existing prospect list in
batches. Progress and any failures are printed to stderr.`,
		Example: strings.Trim(`
  # From a text file (one URL per line)
  xcli prospect-list-import --list-id LIST_ID --file leads.txt --campaign-id CAMPAIGN_ID

  # From a CSV with a linkedin_url column
  xcli prospect-list-import --list-id LIST_ID --file clay-export.csv --campaign-id CAMPAIGN_ID

  # Dry-run to see what would be sent
  xcli prospect-list-import --list-id LIST_ID --file leads.txt --campaign-id CAMPAIGN_ID --dry-run`, "\n"),
		Annotations: map[string]string{},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			if listID == "" {
				return usageErr(fmt.Errorf("--list-id is required"))
			}
			if campaignID == "" {
				return usageErr(fmt.Errorf("--campaign-id is required"))
			}
			if inputFile == "" {
				return usageErr(fmt.Errorf("--file is required"))
			}

			urls, err := readURLsFromFile(inputFile)
			if err != nil {
				return fmt.Errorf("reading file: %w", err)
			}
			if len(urls) == 0 {
				fmt.Fprintln(os.Stderr, "No LinkedIn URLs found in file.")
				return nil
			}

			fmt.Fprintf(os.Stderr, "Found %d URL(s). Batch size: %d\n", len(urls), batchSize)

			if flags.dryRun {
				preview, _ := json.Marshal(map[string]any{
					"dry_run":     true,
					"list_id":     listID,
					"campaign_id": campaignID,
					"url_count":   len(urls),
					"batches":     (len(urls) + batchSize - 1) / batchSize,
					"urls":        urls[:clampMax(5, len(urls))],
				})
				fmt.Fprintln(cmd.OutOrStdout(), string(preview))
				return nil
			}

			c, err := flags.newClient()
			if err != nil {
				return err
			}

			total, failed := 0, 0
			path := "/client/v2/prospect-list/" + listID + "/add-users-to-list"

			for i := 0; i < len(urls); i += batchSize {
				end := i + batchSize
				if end > len(urls) {
					end = len(urls)
				}
				batch := urls[i:end]

				body := map[string]any{
					"listId":                    listID,
					"campaignId":                campaignID,
					"userUrls":                  batch,
					"moveOwnDuplicated":         moveOwn,
					"shouldBeDeletedIfInactive": deleteInactive,
				}

				_, _, err := c.Post(path, body)
				if err != nil {
					fmt.Fprintf(os.Stderr, "batch %d-%d: ERROR: %v\n", i+1, end, err)
					failed += len(batch)
				} else {
					total += len(batch)
					fmt.Fprintf(os.Stderr, "batch %d-%d: OK (%d URLs)\n", i+1, end, len(batch))
				}
			}

			result := map[string]any{
				"list_id":    listID,
				"campaign_id": campaignID,
				"added":      total,
				"failed":     failed,
				"total":      len(urls),
			}
			if flags.asJSON || !isTerminal(cmd.OutOrStdout()) {
				return printJSONFiltered(cmd.OutOrStdout(), result, flags)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Done: %d added, %d failed (total %d)\n", total, failed, len(urls))
			return nil
		},
	}

	cmd.Flags().StringVar(&listID, "list-id", "", "Prospect list ID to add URLs to (required)")
	cmd.Flags().StringVar(&campaignID, "campaign-id", "", "Campaign ID the list belongs to (required)")
	cmd.Flags().StringVar(&inputFile, "file", "", "Path to file of LinkedIn URLs (text or CSV with linkedin_url column)")
	cmd.Flags().IntVar(&batchSize, "batch-size", 50, "Number of URLs per API call")
	cmd.Flags().BoolVar(&moveOwn, "move-own-duplicated", false, "Move URLs already in another of your lists")
	cmd.Flags().BoolVar(&deleteInactive, "delete-if-inactive", false, "Mark added URLs for deletion if they become inactive")
	return cmd
}

// readURLsFromFile reads LinkedIn URLs from a text file (one per line) or CSV (linkedin_url column).
func readURLsFromFile(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	// Peek first line to decide text vs CSV
	buf := bufio.NewReader(f)
	first, _ := buf.ReadString('\n')
	f.Seek(0, io.SeekStart) //nolint:errcheck

	var urls []string

	if strings.Contains(first, ",") {
		// CSV mode
		r := csv.NewReader(f)
		headers, err := r.Read()
		if err != nil {
			return nil, err
		}
		colIdx := -1
		for i, h := range headers {
			if strings.EqualFold(strings.TrimSpace(h), "linkedin_url") ||
				strings.EqualFold(strings.TrimSpace(h), "linkedin url") ||
				strings.EqualFold(strings.TrimSpace(h), "url") {
				colIdx = i
				break
			}
		}
		if colIdx == -1 {
			// Treat first column as URLs
			colIdx = 0
		}
		for {
			row, err := r.Read()
			if err == io.EOF {
				break
			}
			if err != nil {
				continue
			}
			if colIdx < len(row) {
				u := strings.TrimSpace(row[colIdx])
				if isLinkedInURL(u) {
					urls = append(urls, u)
				}
			}
		}
	} else {
		// Plain text mode: one URL per line
		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			u := strings.TrimSpace(scanner.Text())
			if isLinkedInURL(u) {
				urls = append(urls, u)
			}
		}
	}

	return urls, nil
}

func isLinkedInURL(u string) bool {
	return strings.Contains(u, "linkedin.com/in/") || strings.Contains(u, "linkedin.com/pub/")
}

func clampMax(a, b int) int {
	if a < b {
		return a
	}
	return b
}
