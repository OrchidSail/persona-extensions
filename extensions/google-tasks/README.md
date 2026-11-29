# Google Tasks Extension for Persona (v0.5.2)

Minimal, natively secure Persona extension for Google Tasks (`plugin_protocol v1`) with pure **Google Auth Platform Personal Mode** onboarding, generic **Loopback OAuth** (`auth.flows: ["steps", "loopback_oauth"]`) with 100% graceful fallback to manual callback paste, native **`routine_facts`** briefing integration (`en`/`zh-Hans`/`ja`), and zero-token background **proactive reminders** via native `hub.AssistantEvent`.

## Tools (5 total, connectorID `gtasks`)
- `gtasks_list` (`tools.list`, read): list tasklists and tasks by list, view (`all`, `today`, `overdue`, `upcoming`), status, or keyword.
- `gtasks_create` (`tools.list`, direct write): create a task (`due` is date-only `YYYY-MM-DD`); executes directly on user chat commands without mobile confirmation popup.
- `gtasks_update` (`tools.list`, direct write): update title, notes, due date, status, or move order/list; executes directly on user chat commands without mobile confirmation popup.
- `gtasks_complete` (`tools.list`, direct write): mark completed or reopen; executes directly on user chat commands without mobile confirmation popup.
- `gtasks_delete` (`actions.list` + `confirm_always`): permanently delete a task (always requires native mobile confirmation; explicitly rejected by `tools.call`).

## What's New in v0.5.2
- **End-to-End Direct Execution for Routine Writes (`tools.list` / `tools.call`)**: Routed routine reversible writes (`gtasks_create`, `gtasks_update`, `gtasks_complete`) through `connector.tools.list` / `connector.tools.call` so they bypass Hub `connector/gate.go` default-Confirm cards end-to-end without requiring `manager.json` `connector_gate` edits.
- **Irreversible Delete Guard & Anti-Bypass**: Keeps `gtasks_delete` exclusively in `actions.list` / `actions.describe` / `actions.do` with `confirm_always: ["gtasks_delete"]`, and explicitly rejects `gtasks_delete` in `tools.call`.
- **Read-Only `agent_tools` Tightening**: Tightened `contributes.connectors[0].agent_tools` to `["gtasks_list", "gtasks_lists"]` so coding agents receive read-only list tools while the main chat / assistant retains all 5 `gtasks_*` tools.

## What's New in v0.5.1
- Removed `gtasks_create`, `gtasks_update`, `gtasks_complete` from `confirm_always`, keeping only irreversible `gtasks_delete` in `confirm_always`.

## What's New in v0.5.0
- **Generic Loopback OAuth (`loopback_oauth`)**: Declares `auth.flows: ["steps", "loopback_oauth"]` and implements `ext.AuthWithParams` / `ext.AuthCallbackURL(ctx)`.
- **Native `routine_facts`**: Declares `permissions.routine_facts: true` and `contributes.routine_facts: [{"id": "tasks", "title": "Google Tasks"}]`.
- **Zero-Token Background Proactive Reminders (`hub.AssistantEvent`)**: Declares `permissions.hub: ["assistant.events"]` with `proactive_reminders`, `poll_interval_minutes`, and `quiet_hours`; strictly notify-only (never modifies tasks automatically).
- **UI Baseline Preserved**: Keeps `placement: "plugin_page"` (never adds `nav_page`) and declares the attributed Simple Icons vector mark (`assets/icon.png` (rasterized from `assets/icon-source.svg`), CC0-1.0).

## Security
- Network egress strictly restricted to 2 domains: `tasks.googleapis.com` and `oauth2.googleapis.com`.
- Pure Personal Mode: `client_secret_*.json` encrypted at rest in `oauth-client.enc` (AES-256-GCM, `0600`) with `.oauth-client.key` (`0600`); `refresh_token` encrypted at rest in `oauth-token.enc` (AES-256-GCM, `0600`).
- OAuth 2.0 + PKCE (S256) with single-use constant-time verified random `state` anti-CSRF/anti-replay.
- Routine reversible writes run via `tools.call` for the owner assistant only (`agent_tools` restricted to read-only `["gtasks_list", "gtasks_lists"]`); permanent deletion (`gtasks_delete`) stays strictly gated via `actions.do` + `confirm_always`.
