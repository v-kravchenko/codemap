# 0045. The start screen breaks a tie of nav-path

- Status: accepted
- Date: 2026-12-17

## Context

`nav-path` answers the cheapest way to a screen. Ways that cost the same were taken in the order of
the screens' names. On Now in Android the four tabs of MainActivity open TopicNavKey at the same
cost, so the answer went MainActivity -> BookmarksNavKey -> TopicNavKey, while the app starts on
ForYouNavKey, where a user already is with no step. Navigation 3 has no start destination of its
own: the app makes its back stack from a start key, often in a function of its own
(`rememberNavigationState(startKey = ForYouNavKey())`).

Alternatives:

- A cost of 0 for a host opening its start screen. It would change the costs every answer shows and
  the choice between ways that do not cost the same, and a start screen is still one the host opens.
- Ordering ties by the screens' order of registration, or by the first tab. Neither is in the
  bytecode reliably, and the first tab is not the start one on every app.
- Leaving the tie to names, written down as a limitation. The answer stays deterministic but reads as
  wrong to anyone who knows the app.

## Decision

- `navigation.start` lists the calls whose route is the start screen of the screen running them:
  `NavHost` in the `nav2-compose*` presets, `rememberNavBackStack` in `nav3`. A project adds its own
  function that takes the start key as a parameter (the call inside it sees no route).
- The build records the routes handed to them (`start_routes` in the map's meta); such a call opens
  its route too.
- Of ways that cost the same, `nav-path` takes the one through a start screen; then names, as before.
  Costs do not change.

## Consequences

- An answer changes only where a start screen ties with another: on the test app none but the case
  made for it did.
- A start route is a start screen for every host: an app with two hosts starting on different routes
  prefers both in a tie, which only matters where both are on equally cheap ways.
