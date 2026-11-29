# Google Tasks

[Documentation](../README.md) · [Extension source](../../extensions/google-tasks/)

The `google-tasks` extension connects Persona to your Google Tasks lists and tasks using Google Auth Platform Personal Mode OAuth 2.0 + PKCE.

## Capabilities

- **In-app plugin page (`google-tasks`)**: browse task lists and filter tasks by `all`, `today`, `overdue`, or `upcoming`, with guided OAuth onboarding and direct Google Tasks API enablement links.
- **Assistant tools (`gtasks` connector)**:
  - `gtasks_list` (`tools.list`, read-only): list task lists and filter tasks by list, view, status, or keyword.
  - `gtasks_create` (`tools.list`, direct write): create a task (date-only `YYYY-MM-DD` due date) directly from assistant chat commands.
  - `gtasks_update` (`tools.list`, direct write): update title, notes, due date, status, or move tasks directly.
  - `gtasks_complete` (`tools.list`, direct write): mark tasks completed or reopen them directly.
  - `gtasks_delete` (`actions.list` + `confirm_always`): permanently delete a task; always requires native confirmation and is explicitly rejected by `tools.call`.
  - Coding agents (`agent_tools`) receive read-only access (`gtasks_list`, `gtasks_lists`).
- **Routine facts (`routine_facts: tasks`)**: supplies localized (`en`, `zh-Hans`, `ja`) daily task summaries to Persona morning and evening routines.
- **Zero-token proactive reminders (`hub: ["assistant.events"]`)**: lightweight background polling notifies the main conversation only when external due/overdue tasks enter the reminder window, respecting configurable `poll_interval_minutes` and `quiet_hours`, and never modifies tasks automatically.

## Setup & Authentication

1. Open the extension sign-in card or the **Google Tasks** plugin page.
2. Create a Desktop OAuth client in Google Auth Platform Personal Mode and download `client_secret_*.json`.
3. Paste the JSON content into the sign-in flow. Desktop clients complete OAuth automatically via generic loopback OAuth (`auth.flows: ["steps", "loopback_oauth"]`), while remote or older clients fall back to manual callback URL paste.
4. If the new Google Cloud project has not enabled the Google Tasks API yet, follow the direct enablement link shown in the UI and retry without losing your saved token.

## Configuration

| Key | Default | Description |
| --- | --- | --- |
| `default_tasklist` | `@default` | Default Google Tasks list ID when none is specified. |
| `proactive_reminders` | `true` | Enable background polling for due/overdue task reminder events. |
| `poll_interval_minutes` | `15` | Background polling interval in minutes (`5`–`120`). |
| `quiet_hours` | `22:00-08:30` | Local 24-hour quiet window (`HH:MM-HH:MM`, empty disables). |

## Security & Privacy

- Network egress is strictly limited to `tasks.googleapis.com` and `oauth2.googleapis.com`.
- Both `client_secret_*.json` (`oauth-client.enc`) and OAuth refresh tokens (`oauth-token.enc`) are encrypted at rest with AES-256-GCM (`0600`).
- OAuth 2.0 uses PKCE (`S256`) and single-use constant-time verified `state` tokens.
