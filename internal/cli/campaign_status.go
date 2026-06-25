package cli

import (
	"encoding/json"
	"fmt"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"
)

func newCampaignStatusCmd(flags *rootFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "campaign-status",
		Short: "Dashboard: all campaigns with status, type, and activity at a glance",
		Long: `Fetches all campaigns and renders a compact status table.
Useful for a quick morning check before reviewing replies.`,
		Example: strings.Trim(`
  xcli campaign-status
  xcli campaign-status --json
  xcli campaign-status --json | jq '.[] | select(.isActive==true)'`, "\n"),
		Annotations: map[string]string{"mcp:read-only": "true"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRunOK(flags) {
				return nil
			}
			c, err := flags.newClient()
			if err != nil {
				return err
			}

			data, err := c.Get("/client/v2/campaign", nil)
			if err != nil {
				return classifyAPIError(err, flags)
			}

			// Try to unwrap { data: [...] } envelope or bare array
			var campaigns []map[string]any
			var envelope struct {
				Data []map[string]any `json:"data"`
			}
			if json.Unmarshal(data, &campaigns) != nil || len(campaigns) == 0 {
				if json.Unmarshal(data, &envelope) == nil && len(envelope.Data) > 0 {
					campaigns = envelope.Data
				}
			}

			if flags.asJSON || (!isTerminal(cmd.OutOrStdout()) && !flags.plain) {
				return printJSONFiltered(cmd.OutOrStdout(), campaigns, flags)
			}

			if len(campaigns) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), "No campaigns found.")
				return nil
			}

			w := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
			fmt.Fprintln(w, "NAME\tTYPE\tACTIVE\tID")
			fmt.Fprintln(w, "----\t----\t------\t--")
			for _, c := range campaigns {
				name := strField(c, "name", "(unnamed)")
				ctype := strField(c, "type", "-")
				active := "paused"
				if b, ok := c["isActive"].(bool); ok && b {
					active = "active"
				}
				id := strField(c, "id", "-")
				fmt.Fprintf(w, "%s\t%s\t%s\t%s\n",
					truncate(name, 40), truncate(ctype, 20), active, truncate(id, 36))
			}
			w.Flush()
			fmt.Fprintf(cmd.OutOrStdout(), "\n%d campaign(s) total\n", len(campaigns))
			return nil
		},
	}
	return cmd
}

func strField(m map[string]any, key, def string) string {
	if v, ok := m[key]; ok {
		switch s := v.(type) {
		case string:
			return s
		case fmt.Stringer:
			return s.String()
		}
	}
	return def
}
