---
paths:
  - "services/*/event/**"
  - "services/*/api/**/*.proto"
  - "services/*/data/events.go"
  - "services/*/service/events.go"
  - "services/*/pkg/registrar/**"
  - "services/*/biz/**"
  - "services/*/doc/**"
  - "internal/share_proto/event/**"
  - "internal/eventbus/**"
  - "internal/eventcatalog/**"
---

# Keep the event catalog in sync

The architecture doc is the EventCatalog site that the app serves at `/doc/ec/`.
Each module is one domain, documented in `services/<module>/doc/`. Whenever you
change how a module produces or consumes events, update its doc in the same
change. Never leave it for later.

## Layout

```
services/<module>/doc/
  index.mdx                      domain: id = module name in PascalCase; lists services and flows
  services/<Service>/index.mdx   sends / receives: every event the service publishes or handles
  events/<EventName>/index.mdx   one folder per proto event message; id = message name
  flows/<Flow>/index.mdx         steps: service -> event -> service ...
```

- Every resource needs `id`, `name`, `version` and `summary` in its frontmatter.
- Never write `schema.proto` by hand. `task docs:sync` copies it from
  `services/<module>/event/v1/*.proto`. The event folder name must match the
  proto message name, or the sync fails.
- Each flow step takes exactly one node type (`service`, `message`, `flow`,
  `actor`, and others), and
  either `next_step` or `next_steps`, never both. Any other key fails the build.
- To show a flow diagram, use `<Flow id="..." version="..." />`; a bare
  `<Flow />` doesn't render on the flow's own page.

## When to update what

| Change | Update |
|---|---|
| New event message in `event/v1/*.proto` | Add `events/<Name>/index.mdx`, and add it to the producing service's `sends` |
| Topic, version, aggregate or TTL changed in the `(share.event.v1.event)` option | That event's page: summary, badge and the details table |
| Event removed or renamed | Delete or rename its folder, then fix every `sends`, `receives` and flow step that references it |
| A handler added to or removed from a module's `Subscriptions()` (`service/events.go`) | That module's service `receives`, and its consumed-events table |
| A write path starts or stops publishing (`data/events.go`, the outbox, fire-and-forget publishing in biz) | The service's `sends`, the event page's "published after" text, and any flow that covers it |
| A multi-step business process changes | Add or edit `flows/<Flow>/index.mdx` |
| New module | Add `services/<module>/doc/index.mdx` and its service page, even if it has no events yet |
| A service's API surface changes (`api/**/*.proto`) | The service page text, if it names RPCs |
| Event version bumped (breaking) | Keep the old page under `events/<Name>/versioned/<old>/`, and put the new version in the folder's own `index.mdx` |

Write only facts the code backs up: topics, triggers, payload fields and
delivery guarantees. Don't document planned events as if they already exist.

## Verify

After editing the docs, run:

```bash
task docs:build
```

The build must finish without a "Broken link" warning and without errors. If
the change adds a new event, check that its page appears under
`internal/eventcatalog/_site/dist/docs/events/<Name>/`.
