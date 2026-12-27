# AGENTS.md

## Scope

- Parley is one Go binary (`cmd/`, `internal/`) embedding a Solid web app
  (`frontend/`). Follow Studio (`maxexcloo/studio`) for layout, tooling, CI and
  interface conventions, without its plugins or database.
- Kubelab owns the deployment and Radiance's model configuration.

## Invariants

- Speech, transcripts and voice clips stay in memory and go when the session
  ends. Never write them to disk or logs.
- Phones reach only Parley; Parley alone calls Radiance.
- An open Radiance WebSocket keeps its model on the card, so close idle ones.
- Convert numbers and prices in code, never through the translation model.
- Keep languages and their registers as data, so adding one needs no new screen
  or route.

## Verification

Run `mise run check`.
