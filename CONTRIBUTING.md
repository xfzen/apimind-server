# Contributing

ApiMind Server changes should be small, test-backed, and keep MongoDB and YApi compatibility explicit.

Before submitting a change:

```bash
make generate
make test
make build
```

Run `make verify` when Docker and MongoDB 8.0.26 are available. MongoDB currently requires a Linux kernel earlier than 6.19; do not bypass its startup protection. Generated contract files must be regenerated, committed, and byte-stable. Do not add cross-repository relative imports, runtime reads from sibling repositories, default credentials, PostgreSQL runtime claims, or Docker compilation stages.

Changes to compatibility versions, public routes, MCP tools, storage behavior, embedded third-party assets, or source provenance require corresponding contract and notice updates.

`CLA.md`, `COMMERCIAL-LICENSE.md`, and the BUSL template are non-effective legal-review drafts. Opening a pull request does not constitute acceptance of a CLA or grant rights beyond applicable existing notices. Maintainers must obtain legal direction before changing that status.
