# Extrovert CLI (`xcli`)

[![CI](https://github.com/BKproduct/extrovert-cli/actions/workflows/ci.yml/badge.svg)](https://github.com/BKproduct/extrovert-cli/actions/workflows/ci.yml)

**Every Extrovert operation as a scriptable CLI — plus bulk file import, batch lookups, and campaign dashboards the MCP can't provide.**

The [Extrovert MCP](https://mcp.goextrovert.com) works great inside Claude sessions but stops at the Claude boundary. `xcli` brings all 60+ API operations to your terminal, scripts, and cron jobs, and adds four power features the MCP can't do.

## Install

```bash
go install github.com/BKproduct/extrovert-cli/cmd/xcli@latest
```

Requires Go 1.21+. The binary lands in `~/go/bin/xcli` (make sure `~/go/bin` is on your `PATH`).

**macOS one-liner (if Go is installed):**
```bash
go install github.com/BKproduct/extrovert-cli/cmd/xcli@latest && xcli doctor
```

## Authentication

Get your API key from **Extrovert Settings → API**, then export it:

```bash
export EXTROVERT_REST_API_KEY=your-key-here
```

Add it to your shell profile (`~/.zshrc` / `~/.bashrc`) to persist across sessions. The CLI passes it as the `X-API-Key` header on every request. Config file lives at `~/.config/xcli/config.toml` (created on first run).

## Quick Start

```bash
xcli doctor                                             # verify key + connectivity
xcli client campaign-api-get-list --json               # list all campaigns with IDs
xcli campaign-status                                   # dashboard: status, type, active/paused
xcli prospect-list-import --list-id ID --file leads.csv --campaign-id ID   # bulk import
xcli prospects-batch-find --file urls.txt --json       # check which URLs already exist
xcli campaign-clone CAMPAIGN_ID --new-list 'Wave 2'    # duplicate + fresh list
```

## CLI-only Features

Four operations the Extrovert MCP cannot do:

### `campaign-status` — Status dashboard
One-table view of all campaigns: name, type, active/paused status, ID.
```bash
xcli campaign-status
xcli campaign-status --json | jq '.[] | select(.isActive==true)'
```

### `prospect-list-import` — Bulk CSV/file import
Add hundreds of LinkedIn URLs from a CSV or text file. Reads `linkedin_url` column from CSV or one URL per line from plain text. Sends in configurable batches (default 50).
```bash
xcli prospect-list-import --list-id LIST_ID --file clay-export.csv --campaign-id CAMPAIGN_ID
xcli prospect-list-import --list-id LIST_ID --file leads.txt --campaign-id CAMPAIGN_ID --batch-size 25
xcli prospect-list-import --list-id LIST_ID --file leads.csv --campaign-id CAMPAIGN_ID --dry-run
```

### `prospects-batch-find` — Batch URL lookup
Check which LinkedIn URLs from a file already exist in your Extrovert account (and their status). The MCP requires one API call per URL; this batches the entire file.
```bash
xcli prospects-batch-find --file new-leads.txt
xcli prospects-batch-find --file leads.txt --json --select linkedinUrl,status
```

### `campaign-clone` — Clone + new list
Duplicate a campaign and immediately create a fresh empty prospect list attached to it — ready for a new outreach wave.
```bash
xcli campaign-clone CAMPAIGN_ID --new-list 'Wave 3 UK accountants'
xcli campaign-clone CAMPAIGN_ID   # just duplicate, no new list
xcli campaign-clone CAMPAIGN_ID --new-list 'Test' --dry-run
```

## All Commands

### Novel commands
| Command | What it does |
|---|---|
| `campaign-status` | Dashboard: all campaigns, status, type at a glance |
| `prospect-list-import` | Bulk-add LinkedIn URLs from CSV or text file |
| `prospects-batch-find` | Check which URLs exist in Extrovert from a file |
| `campaign-clone` | Duplicate campaign + optionally create a new prospect list |

### API commands (`client` subgroup)

All 60+ Extrovert API endpoints are exposed as `xcli client <operation>`:

**Campaigns**
- `campaign-api-create` — Create a new campaign (TARGET_USER or KEYWORD type)
- `campaign-api-delete` — Permanently delete a campaign
- `campaign-api-duplicate` — Copy a campaign (settings only, no prospects/topics)
- `campaign-api-get-list` — List all visible campaigns
- `campaign-api-get-one` — Load full campaign details
- `campaign-api-share` — Update sharing settings (specific users or whole team)
- `campaign-api-start` — Activate a campaign
- `campaign-api-stop` — Pause a campaign
- `campaign-api-transfer` — Transfer to another owner
- `campaign-api-update` — Update editable fields

**Insights** (content hints attached to a Context)
- `campaign-insight-api-create` — Add an Insight to a Context
- `campaign-insight-api-delete` — Delete an Insight
- `campaign-insight-api-get-by-id` — Load one Insight
- `campaign-insight-api-get-context-list` — List all Insights on a Context
- `campaign-insight-api-update` — Update Insight text

**DM Playbook**
- `dm-playbook-api-create` — Add a playbook entry to a Context
- `dm-playbook-api-delete` — Delete a playbook entry
- `dm-playbook-api-get-by-id` — Load one entry
- `dm-playbook-api-get-context-list` — List all entries on a Context
- `dm-playbook-api-update` — Update entry text

**Monitored Topics / Keywords** (Topic campaigns)
- `keyword-api-get-by-campaign` — List topics bound to a Topic campaign
- `keyword-api-toggle-bulk` — Replace full topic set on a campaign

**Prospect Lists**
- `prospect-list-api-add-users-to-list` — Add LinkedIn URLs to an existing list
- `prospect-list-api-create-list` — Create a list and seed it with URLs
- `prospect-list-api-delete` — Delete a list and all its prospects
- `prospect-list-api-delete-inactive` — Remove inactive profiles from a list
- `prospect-list-api-get-campaign-lists` — List all lists in a campaign
- `prospect-list-api-get-one-list` — Load one list with counters
- `prospect-list-api-update` — Rename a list

**Prospects**
- `prospects-api-delete-selected` — Delete selected prospects
- `prospects-api-find-by-linked-in-url` — Find a prospect by LinkedIn URL
- `prospects-api-get` — Load one prospect by ID
- `prospects-api-list` — List prospects with filters and pagination
- `prospects-api-mark-important` — Flag/unflag a prospect
- `prospects-api-move` — Move prospects between lists

**Monitored Topics** (management)
- `relevant-post-tag-api-create` — Create a new Monitored Topic
- `relevant-post-tag-api-delete` — Delete a Monitored Topic
- `relevant-post-tag-api-get-owner-list` — List topics owned by a user
- `relevant-post-tag-api-update` — Rename/update a topic

**Comment Examples** (Style training data)
- `response-post-example-api-create` — Add a sample comment to a Style
- `response-post-example-api-delete` — Delete a sample comment
- `response-post-example-api-get-style-list` — List all examples for a Style
- `response-post-example-api-update` — Update example text

**Single-prospect operations** (target-user API)
- `target-user-api-add-prospect-to-list` — Add one prospect by LinkedIn URL
- `target-user-api-get-prospects-urls-list-with-statistics` — List prospects with engagement stats
- `target-user-api-remove-prospect-from-list` — Remove one prospect from a campaign
- `target-user-api-remove-prospect-from-workspace` — Remove one prospect from all campaigns team-wide

**Users**
- `user-api-list-team-members` — List all team members

**Contexts**
- `user-context-api-create` — Create a Context
- `user-context-api-delete` — Delete a Context
- `user-context-api-duplicate` — Copy a Context (including Insights and DM playbook)
- `user-context-api-get-by-id` — Load one Context
- `user-context-api-get-owner-list` — List all Contexts for a user
- `user-context-api-update` — Update Context name and description texts

**Styles**
- `user-style-api-create` — Create a Style
- `user-style-api-delete` — Delete a Style
- `user-style-api-duplicate` — Copy a Style (including CommentExamples)
- `user-style-api-get-by-id` — Load one Style
- `user-style-api-get-owner-list` — List all Styles for a user
- `user-style-api-update` — Update Style name, instructions, learning mode

**Workspace**
- `workspace-api-get-current-plan-features` — Current plan name, feature flags, quotas

### Utility commands
| Command | What it does |
|---|---|
| `doctor` | Check auth, config, and API connectivity |
| `auth` | Manage API key (`setup`, `status`, `set-token`, `logout`) |
| `agent-context` | Emit JSON describing this CLI for agents |
| `profile` | Save/load named flag sets (`save`, `list`, `show`, `use`, `delete`) |
| `import` | Bulk-import via JSONL file |
| `which` | Find the command that implements a capability |
| `feedback` | Record CLI feedback locally |

## Output Formats

```bash
xcli client campaign-api-get-list                    # human table (default)
xcli client campaign-api-get-list --json             # JSON
xcli client campaign-api-get-list --json --select id,name,isActive  # field filter
xcli client campaign-api-get-list --compact          # key fields only (id, name, status)
xcli client campaign-api-create --name test --dry-run  # show request, don't send
xcli client campaign-api-get-list --agent            # JSON + compact + no prompts + no color
```

## Agent / Script Usage

- `--agent` — sets `--json --compact --no-input --no-color --yes` in one flag
- `--dry-run` — show request without sending (works on every command)
- `--select id,name` — return only the fields you need (reduces token usage)
- `--idempotent` — treat already-exists errors on create as success
- `--ignore-missing` — treat not-found on delete as success
- `--yes` — skip confirmation on destructive operations
- Exit codes: `0` success · `2` usage error · `3` not found · `4` auth error · `5` API error · `7` rate limited · `10` config error

## Troubleshooting

| Symptom | Fix |
|---|---|
| `Error: missing EXTROVERT_REST_API_KEY` | `export EXTROVERT_REST_API_KEY=your-key` (from Extrovert Settings → API) |
| `HTTP 401 Unauthorized` | Key expired or wrong workspace — regenerate in Extrovert Settings |
| `xcli: command not found` | Add `~/go/bin` to `PATH`: `export PATH="$HOME/go/bin:$PATH"` |
| `prospects-batch-find: no results` | Check file has one LinkedIn URL per line (`https://linkedin.com/in/...`) |

Run `xcli doctor` to diagnose auth and connectivity issues.

## Recipes

**Morning check before outreach:**
```bash
xcli campaign-status --json | jq '.[] | select(.isActive==true) | {name, id}'
```

**Add Clay/Apollo export to a campaign:**
```bash
xcli prospect-list-import --list-id LIST_ID --file export.csv --campaign-id CAMPAIGN_ID
```

**De-duplicate before importing:**
```bash
xcli prospects-batch-find --file new-leads.txt --json | jq '.[] | select(.found==true) | .url'
```

**Clone campaign for a new segment:**
```bash
xcli campaign-clone CAMPAIGN_ID --new-list 'Saffery contacts June'
# Then import your segment's LinkedIn URLs into the new list
xcli prospect-list-import --list-id NEW_LIST_ID --file segment.csv --campaign-id NEW_CAMPAIGN_ID
```

**Script: check if campaign is active before firing:**
```bash
IS_ACTIVE=$(xcli client campaign-api-get-one CAMPAIGN_ID --json | jq -r '.isActive')
if [ "$IS_ACTIVE" = "true" ]; then
  echo "Campaign is running"
fi
```

## Build from source

```bash
git clone https://github.com/BKproduct/extrovert-cli
cd extrovert-cli
go build -o xcli ./cmd/xcli/
./xcli --version
```

## Development

```bash
make build   # builds bin/xcli
make test
```

Work happens on a branch and is merged through a pull request. CI runs build, vet and test on every pull request. Changes are listed in [CHANGELOG.md](CHANGELOG.md).

## License

Apache 2.0 — see [LICENSE](LICENSE).
