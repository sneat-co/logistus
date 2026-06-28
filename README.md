# logistus

Logistics product — consolidated home for the **logist-app** frontend and the
logistus Go backend, extracted from `logist-apps` and `sneat-mod-logistus`.

- `frontend/` — Nx/Angular/Ionic workspace (`logist-app`).
- `backend/` — Go module `github.com/sneat-co/logistus/backend`.

CI: shared [`sneat-co/cicd`](https://github.com/sneat-co/cicd) reusable workflows.

**License:** [AGPL-3.0](LICENSE)

## Standards

This is a **Sneat extension** — build it against the shared platform standards:

- **[Sneat extension standards](https://github.com/sneat-co/sneat-libs/blob/main/docs/extension-standards/README.md)** — backend wiring, frontend apps, and UX conventions.
- **[Frontend UX standards](https://github.com/sneat-co/sneat-specs/blob/main/standards/frontend-ux/README.md)** — cards, buttons, lists, page layout, forms, modals, and loading/empty/error states.
- **[Screen flows & the UI component checklist](https://github.com/sneat-co/sneat-specs/blob/main/standards/frontend-ux/flows.md)** — read **before** building any form, page, or wizard: it covers how screens connect (entry → action → exit) so they don't end up orphaned.
