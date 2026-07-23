# Contributing

ApiMind Server changes should be small, test-backed, and keep MongoDB and YApi compatibility explicit.

Before submitting a change:

```bash
make generate
make test
make build
```

Run `make verify` when Docker and MongoDB 7.0.37 are available. Generated contract files must be regenerated, committed, and byte-stable. Do not add cross-repository relative imports, runtime reads from sibling repositories, default credentials, PostgreSQL runtime claims, or Docker compilation stages.

Changes to compatibility versions, public routes, MCP tools, storage behavior, embedded third-party assets, or source provenance require corresponding contract and notice updates.

External contributions are welcome. Every pull request must include this
statement in its description:

> I have read and agree to the ApiMind Contributor License Agreement for this
> contribution.

The authenticated pull request records acceptance of [`CLA.md`](CLA.md).
Contributors submitting on behalf of an organization must have authority to
grant the rights described there. Clearly identify third-party material and
its license.
