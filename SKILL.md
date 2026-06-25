---
name: pp-extrovert
description: "Every Extrovert operation as a scriptable CLI — plus bulk file import, offline search, and campaign dashboards the... Trigger phrases: `check extrovert campaign status`, `add linkedin leads to extrovert`, `import prospects to extrovert`, `start or stop extrovert campaign`, `find prospect in extrovert`, `use extrovert`, `run extrovert`."
author: "BKproduct"
license: "Apache-2.0"
argument-hint: "<command> [args] | install cli|mcp"
allowed-tools: "Read Bash"
metadata:
  openclaw:
    requires:
      bins:
        - xcli
---

# Extrovert — Printing Press CLI

## Prerequisites: Install the CLI

This skill drives the `xcli` binary. **You must verify the CLI is installed before invoking any command from this skill.** If it is missing, install it first:

1. Install via the Printing Press installer:
   ```bash
   npx -y @mvanhorn/printing-press install extrovert --cli-only
   ```
2. Verify: `xcli --version`
3. Ensure `$GOPATH/bin` (or `$HOME/go/bin`) is on `$PATH`.

If the `npx` install fails before this CLI has a public-library category, install Node or use the category-specific Go fallback after publish.

If `--version` reports "command not found" after install, the install step did not put the binary on `$PATH`. Do not proceed with skill commands until verification succeeds.

The Extrovert MCP works great in Claude sessions but stops at the Claude boundary. This CLI brings all 40+ API operations to your terminal, scripts, and cron jobs. Add a local SQLite cache and you get offline prospect search, bulk CSV import, and aggregated campaign views no single API call can produce.

## When to Use This CLI

Use xcli in scripts that read a CRM export and add leads to a campaign, in agents that need to check campaign status before firing, or any time you need to bulk-import LinkedIn URLs from a file. It also works well as a daily cron to sync Extrovert data locally so agents can query it without hitting the API.

## Unique Capabilities

These capabilities aren't available in any other tool for this API.

### Operational visibility
- **`campaign-status`** — One-table view of all campaigns with status, prospect count, and activity — no API call gives this.

  _Agents can instantly check which campaigns are active/paused before deciding to start or stop one._

  ```bash
  xcli campaign-status --json
  ```
- **`campaign-clone`** — Duplicate a campaign and immediately attach a fresh empty prospect list — ready for a new outreach wave.

  _Quickly spin up a new campaign wave with the same settings but a clean prospect list._

  ```bash
  xcli campaign-clone CAMPAIGN_ID --new-list 'Wave 3 UK accountants'
  ```

### Bulk operations
- **`prospect-list-import`** — Load hundreds of LinkedIn URLs from a CSV or text file into a prospect list in batches.

  _Use when you have a CRM export or Apollo/Clay output and need to add it to an Extrovert campaign at once._

  ```bash
  xcli prospect-list-import --list-id abc123 --file /path/to/leads.csv --campaign-id xyz
  ```
- **`prospects-batch-find`** — Check which LinkedIn URLs from a file are already in your Extrovert account and their current status.

  _Run before importing to avoid adding duplicates or prospects already in a different campaign._

  ```bash
  xcli prospects-batch-find --file /path/to/urls.txt --json
  ```

## Command Reference

**client** — Manage client

- `xcli client campaign-api-create` — Creates a new campaign. The campaign owner must already have a Style and a Context. Two types (backend values...
- `xcli client campaign-api-delete` — Permanently deletes a campaign. Irreversible. Optionally also rejects every post of this campaign that is still...
- `xcli client campaign-api-duplicate` — Creates a copy of an existing campaign. Copied: Style, Context, post filter, connecting and DM settings,...
- `xcli client campaign-api-get-list` — Returns all campaigns visible to the current user (both types: `TARGET_USER` and `KEYWORD` — user-facing...
- `xcli client campaign-api-get-one` — Loads full details of a single campaign, including linked Style and Context, postActivityFilter, connectingSettings,...
- `xcli client campaign-api-share` — Updates campaign sharing settings. Pass explicit user ids in `usersIds` to share with specific teammates, or set...
- `xcli client campaign-api-start` — Activates a campaign (sets `isActive` to `true`): the post feed resumes updating, DM drafts are suggested again, and...
- `xcli client campaign-api-stop` — Pauses a campaign (sets `isActive` to `false`): the post feed stops updating, no DM drafts are suggested, and no...
- `xcli client campaign-api-transfer` — Transfers the campaign to another owner. The target owner must also receive a compatible Context and Style because...
- `xcli client campaign-api-update` — Updates the editable fields of an existing campaign. `id`, `name`, `userStyleId`, `userContextId`, `postMaxAgeDays`,...
- `xcli client campaign-insight-api-create` — Adds a new Insight to a Context. Each Insight should be a single, focused idea, fact, or point of view the LLM can...
- `xcli client campaign-insight-api-delete` — Permanently deletes an Insight. Note: deleting the parent Context cascades to all its Insights automatically — you...
- `xcli client campaign-insight-api-get-by-id` — Loads a single Insight by id.
- `xcli client campaign-insight-api-get-context-list` — Returns all Insights attached to the given Context. An Insight is a single idea, fact, or point of view (industry...
- `xcli client campaign-insight-api-update` — Replaces the text of an existing Insight. Text limit: 750 characters.
- `xcli client dm-playbook-api-create` — Adds a new DM playbook entry to a Context. Each entry is one self-contained playbook element used as context when...
- `xcli client dm-playbook-api-delete` — Permanently deletes a DM playbook entry. Note: deleting the parent Context cascades to all its DM playbook entries...
- `xcli client dm-playbook-api-get-by-id` — Loads a single DM playbook entry by id.
- `xcli client dm-playbook-api-get-context-list` — Returns all DM playbook entries attached to the given Context. A DM playbook entry is a playbook element (message...
- `xcli client dm-playbook-api-update` — Replaces the text of an existing DM playbook entry. Text limit: 750 characters.
- `xcli client keyword-api-get-by-campaign` — Returns all Monitored Topics attached to a Topic campaign — these are the topics the campaign uses to collect...
- `xcli client keyword-api-toggle-bulk` — Replaces the full set of Monitored Topics that a Topic campaign uses to collect relevant posts. Pass the full target...
- `xcli client prospect-list-api-add-users-to-list` — Adds LinkedIn profile URLs to an existing prospect list. Same validation and duplicate rules as create-list. The...
- `xcli client prospect-list-api-create-list` — Creates a new prospect list inside the given campaign and seeds it with the provided LinkedIn profile URLs. The...
- `xcli client prospect-list-api-delete` — Deletes a prospect list and all its prospects. Pass `listId` and `campaignId` together.
- `xcli client prospect-list-api-delete-inactive` — Deletes prospects with inactive LinkedIn profiles in the given scope. The prospect list itself is kept. Scope: pass...
- `xcli client prospect-list-api-get-campaign-lists` — Returns all prospect lists attached to a campaign. Each list groups LinkedIn prospect URLs and exposes counters...
- `xcli client prospect-list-api-get-one-list` — Loads a single prospect list by id, including counters and the parent campaign id.
- `xcli client prospect-list-api-update` — Renames a prospect list. The link to the parent campaign is preserved — `campaignId` is used only for...
- `xcli client prospects-api-delete-selected` — Deletes prospects so they stop appearing in campaign lists. Two modes: (1) When `areAllSelected` is false, each...
- `xcli client prospects-api-find-by-linked-in-url` — Checks whether a LinkedIn profile URL already exists among the team's prospects and returns all matching prospect...
- `xcli client prospects-api-get` — Loads one prospect by id with the current campaign/list bindings, flags, connection data, and lightweight statistics.
- `xcli client prospects-api-list` — Returns visible prospects with their campaign/list bindings and optional pagination information. Use `listId` to...
- `xcli client prospects-api-mark-important` — Single-prospect operation: updates the important flag for one prospect.
- `xcli client prospects-api-move` — Moves prospects between lists or into a new list inside the target campaign. Pass one item in `prospectsIds` for a...
- `xcli client relevant-post-tag-api-create` — Creates a new Monitored Topic owned by the given user. New topics are not bound to any campaign yet.
- `xcli client relevant-post-tag-api-delete` — Permanently deletes a Monitored Topic. Cascade: (1) any Topic campaign bound to this topic loses the binding — the...
- `xcli client relevant-post-tag-api-get-owner-list` — Returns all Monitored Topics owned by the given user. A Monitored Topic is a named matching criterion used to decide...
- `xcli client relevant-post-tag-api-update` — Updates the name and description of an existing Monitored Topic. Existing bindings to Topic campaigns are preserved....
- `xcli client response-post-example-api-create` — Adds a new CommentExample to a Style. The text should be a complete, polished sample comment in the desired tone of...
- `xcli client response-post-example-api-delete` — Permanently deletes a CommentExample. Note: deleting the parent Style cascades to all its CommentExamples...
- `xcli client response-post-example-api-get-style-list` — Returns all CommentExample entries attached to the given Style. A CommentExample is a full sample comment (either...
- `xcli client response-post-example-api-update` — Replaces the `text` of an existing CommentExample. Text limit: 1250 characters. Changes take effect immediately —...
- `xcli client target-user-api-add-prospect-to-list` — Single-prospect operation: adds one prospect to a prospect list inside a campaign. If the prospect already exists...
- `xcli client target-user-api-get-prospects-urls-list-with-statistics` — Returns prospects in a campaign together with their list membership and per-prospect engagement counters (posts...
- `xcli client target-user-api-remove-prospect-from-list` — Single-prospect operation: removes one prospect from one campaign. The prospect record may still exist in other...
- `xcli client target-user-api-remove-prospect-from-workspace` — Single-prospect operation with team-wide scope: removes one prospect from every campaign across every teammate in...
- `xcli client user-api-list-team-members` — Returns all users visible to the current user inside their selected team. Optionally narrow the result by...
- `xcli client user-context-api-create` — Creates a new Context for a user.
- `xcli client user-context-api-delete` — Permanently deletes a Context. The call fails with a 403 error if any active (non-deleted) Campaign references this...
- `xcli client user-context-api-duplicate` — Creates a copy of an existing Context for the destination user. The copy includes both description fields (about the...
- `xcli client user-context-api-get-by-id` — Loads a single Context by id with the full about-the-company and about-the-user description texts.
- `xcli client user-context-api-get-owner-list` — Returns all Contexts owned by the given user. Each Context holds two free-form texts (about the company and about...
- `xcli client user-context-api-update` — Updates the name and the two free-form description fields (about the company and about the user) of an existing...
- `xcli client user-style-api-create` — Creates a new Style for the given user.
- `xcli client user-style-api-delete` — Permanently deletes a Style. The call fails with a 403 error if any active (non-deleted) Campaign references this...
- `xcli client user-style-api-duplicate` — Creates a copy of an existing Style for the destination user. The copy includes the name, `isLearningModeEnabled`,...
- `xcli client user-style-api-get-by-id` — Loads a single Style by id. The Style's CommentExamples are not included.
- `xcli client user-style-api-get-owner-list` — Returns all Styles owned by the given user. A Style is a named writing-style profile (tone, vocabulary, structure)...
- `xcli client user-style-api-update` — Updates an existing Style. `name` and `isLearningModeEnabled` are replaced with the provided values; the two...
- `xcli client workspace-api-get-current-plan-features` — Returns the capabilities granted by the workspace's current plan: `planName`, `isPlanActive`, the list of boolean...


### Finding the right command

When you know what you want to do but not which command does it, ask the CLI directly:

```bash
xcli which "<capability in your own words>"
```

`which` resolves a natural-language capability query to the best matching command from this CLI's curated feature index. Exit code `0` means at least one match; exit code `2` means no confident match — fall back to `--help` or use a narrower query.

## Recipes


### Add Clay export to a campaign

```bash
xcli prospect-list import --list-id LIST_ID --file clay-export.csv --campaign-id CAMPAIGN_ID
```

Reads linkedin_url column from CSV, chunks into batches of 50, adds all to the prospect list.

### Check which leads are already tracked

```bash
xcli prospects batch-find --file new-leads.txt --json --select linkedinUrl,status,campaignId
```

Returns status for each URL — skip ones already in a campaign.

### Dashboard before your morning outreach

```bash
xcli campaign status --json | jq '.[] | select(.status=="active")'
```

Shows only running campaigns so you know what's live before manually reviewing replies.

### Clone campaign for a new target segment

```bash
xcli campaign clone CAMPAIGN_ID --new-list --list-name 'Saffery contacts June'
```

Duplicates settings + creates a new empty list; then import the next batch of LinkedIn URLs.

### Offline search with field filtering

```bash
xcli search 'bishop fleming' --agent --select linkedinUrl,status,prospectListId
```

FTS over synced prospects — no API call; --agent flag returns clean JSON for downstream processing.

## Auth Setup

Set EXTROVERT_REST_API_KEY in your environment (found in Extrovert Settings → API). The CLI passes it as the X-API-Key header on every request.

Run `xcli doctor` to verify setup.

## Agent Mode

Add `--agent` to any command. Expands to: `--json --compact --no-input --no-color --yes`.

- **Pipeable** — JSON on stdout, errors on stderr
- **Filterable** — `--select` keeps a subset of fields. Dotted paths descend into nested structures; arrays traverse element-wise. Critical for keeping context small on verbose APIs:

  ```bash
  xcli client campaign-api-create --name example-resource --agent --select id,name,status
  ```
- **Previewable** — `--dry-run` shows the request without sending
- **Non-interactive** — never prompts, every input is a flag
- **Explicit retries** — use `--idempotent` only when an already-existing create should count as success, and `--ignore-missing` only when a missing delete target should count as success

## Agent Feedback

When you (or the agent) notice something off about this CLI, record it:

```
xcli feedback "the --since flag is inclusive but docs say exclusive"
xcli feedback --stdin < notes.txt
xcli feedback list --json --limit 10
```

Entries are stored locally at `~/.xcli/feedback.jsonl`. They are never POSTed unless `EXTROVERT_FEEDBACK_ENDPOINT` is set AND either `--send` is passed or `EXTROVERT_FEEDBACK_AUTO_SEND=true`. Default behavior is local-only.

Write what *surprised* you, not a bug report. Short, specific, one line: that is the part that compounds.

## Output Delivery

Every command accepts `--deliver <sink>`. The output goes to the named sink in addition to (or instead of) stdout, so agents can route command results without hand-piping. Three sinks are supported:

| Sink | Effect |
|------|--------|
| `stdout` | Default; write to stdout only |
| `file:<path>` | Atomically write output to `<path>` (tmp + rename) |
| `webhook:<url>` | POST the output body to the URL (`application/json` or `application/x-ndjson` when `--compact`) |

Unknown schemes are refused with a structured error naming the supported set. Webhook failures return non-zero and log the URL + HTTP status on stderr.

## Named Profiles

A profile is a saved set of flag values, reused across invocations. Use it when a scheduled agent calls the same command every run with the same configuration - HeyGen's "Beacon" pattern.

```
xcli profile save briefing --json
xcli --profile briefing client campaign-api-create --name example-resource
xcli profile list --json
xcli profile show briefing
xcli profile delete briefing --yes
```

Explicit flags always win over profile values; profile values win over defaults. `agent-context` lists all available profiles under `available_profiles` so introspecting agents discover them at runtime.

## Exit Codes

| Code | Meaning |
|------|---------|
| 0 | Success |
| 2 | Usage error (wrong arguments) |
| 3 | Resource not found |
| 4 | Authentication required |
| 5 | API error (upstream issue) |
| 7 | Rate limited (wait and retry) |
| 10 | Config error |

## Argument Parsing

Parse `$ARGUMENTS`:

1. **Empty, `help`, or `--help`** → show `xcli --help` output
2. **Starts with `install`** → ends with `mcp` → MCP installation; otherwise → see Prerequisites above
3. **Anything else** → Direct Use (execute as CLI command with `--agent`)

## MCP Server Installation

Install the MCP binary from this CLI's published public-library entry or pre-built release, then register it:

```bash
claude mcp add extrovert-pp-mcp -- extrovert-pp-mcp
```

Verify: `claude mcp list`

## Direct Use

1. Check if installed: `which xcli`
   If not found, offer to install (see Prerequisites at the top of this skill).
2. Match the user query to the best command from the Unique Capabilities and Command Reference above.
3. Execute with the `--agent` flag:
   ```bash
   xcli <command> [subcommand] [args] --agent
   ```
4. If ambiguous, drill into subcommand help: `xcli <command> --help`.
