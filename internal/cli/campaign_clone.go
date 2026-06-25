package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

func newCampaignCloneCmd(flags *rootFlags) *cobra.Command {
	var newListName string
	var newListCampaignID string

	cmd := &cobra.Command{
		Use:   "campaign-clone <campaign-id>",
		Short: "Duplicate a campaign and optionally attach a fresh prospect list",
		Long: `Duplicates a campaign (same settings, context, style) and optionally
creates a new empty prospect list assigned to the cloned campaign.
Useful for spinning up a new outreach wave targeting a different segment.`,
		Example: strings.Trim(`
  # Clone and create a new list in one step
  xcli campaign-clone CAMPAIGN_ID --new-list "Wave 3 UK accountants"

  # Just duplicate the campaign (no new list)
  xcli campaign-clone CAMPAIGN_ID

  # Dry-run
  xcli campaign-clone CAMPAIGN_ID --new-list "Test wave" --dry-run`, "\n"),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return cmd.Help()
			}
			if dryRunOK(flags) {
				fmt.Fprintf(cmd.OutOrStdout(), "dry-run: would duplicate campaign %s", args[0])
				if newListName != "" {
					fmt.Fprintf(cmd.OutOrStdout(), " and create prospect list %q", newListName)
				}
				fmt.Fprintln(cmd.OutOrStdout())
				return nil
			}

			c, err := flags.newClient()
			if err != nil {
				return err
			}

			// Step 1: Duplicate the campaign
			dupPath := "/client/v2/campaign/" + args[0] + "/duplicate"
			dupData, _, err := c.Post(dupPath, map[string]any{})
			if err != nil {
				return fmt.Errorf("duplicating campaign: %w", classifyAPIError(err, flags))
			}

			// Extract new campaign ID from response
			var cloned map[string]any
			var envelope struct {
				Data map[string]any `json:"data"`
			}
			newCampaignID := ""
			if json.Unmarshal(dupData, &cloned) == nil {
				newCampaignID = strField(cloned, "id", "")
			}
			if newCampaignID == "" {
				if json.Unmarshal(dupData, &envelope) == nil {
					newCampaignID = strField(envelope.Data, "id", "")
					cloned = envelope.Data
				}
			}

			fmt.Fprintf(os.Stderr, "Campaign duplicated: %s\n", newCampaignID)

			// Step 2: Optionally create a new prospect list
			var newList map[string]any
			if newListName != "" {
				cid := newCampaignID
				if newListCampaignID != "" {
					cid = newListCampaignID
				}
				if cid == "" {
					fmt.Fprintln(os.Stderr, "warning: could not determine new campaign ID for list creation; use --campaign-id to specify")
				} else {
					listBody := map[string]any{
						"listName":   newListName,
						"campaignId": cid,
						"userUrls":   []string{},
					}
					listData, _, err := c.Post("/client/v2/prospect-list", listBody)
					if err != nil {
						fmt.Fprintf(os.Stderr, "warning: prospect list creation failed: %v\n", err)
					} else {
						json.Unmarshal(listData, &newList) //nolint:errcheck
						fmt.Fprintf(os.Stderr, "Prospect list created: %s\n", newListName)
					}
				}
			}

			result := map[string]any{
				"cloned_campaign": cloned,
				"new_list":        newList,
			}
			if flags.asJSON || !isTerminal(cmd.OutOrStdout()) {
				return printJSONFiltered(cmd.OutOrStdout(), result, flags)
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Campaign cloned: %s\n", newCampaignID)
			if newListName != "" && newList != nil {
				fmt.Fprintf(cmd.OutOrStdout(), "New list: %s\n", newListName)
			}
			fmt.Fprintln(cmd.OutOrStdout(), "\nNext: import LinkedIn URLs with prospect-list-import --list-id <id>")
			return nil
		},
	}

	cmd.Flags().StringVar(&newListName, "new-list", "", "Create a new empty prospect list with this name and attach it to the cloned campaign")
	cmd.Flags().StringVar(&newListCampaignID, "campaign-id", "", "Override campaign ID to use for the new list (default: use the cloned campaign's ID)")
	return cmd
}
