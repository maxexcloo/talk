# AGENTS.md

## Scope

- Talk is one Go binary (`cmd/`, `internal/`) embedding a Solid web app
  (`frontend/`). Follow Studio (`maxexcloo/studio`) for layout, tooling, CI and
  interface conventions, without its plugins or database.
- Kubelab owns the deployment and Radiance's model configuration.

## Invariants

- Speech, transcripts, photos and voice clips stay in memory and go when the session
  ends. Never write them to disk or logs.
- Phones reach only Talk; Talk alone calls Radiance.
- An open Radiance WebSocket keeps its model on the card, so close idle ones.
- Convert numbers and prices in code (`internal/numbers`), never through the
  translation model. Leave a word alone when it might not be a number.
- Keep languages and their registers as data (`internal/language`), so adding one
  needs no new screen or route.
- A phone keeps the turn under way and resends it, so Talk holds nothing a
  reconnecting phone needs.
- `/guest` is open to anyone, so it serves only the app, the languages and
  conversations in a room the guest can name. Everything else needs the sign-in
  in front of Talk.
- Amber means a microphone is on, and nothing else is amber.

## Verification

Run `mise run check`. `mise run dev:fake` runs the app without a Radiance.
