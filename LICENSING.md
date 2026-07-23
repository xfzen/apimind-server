# ApiMind Server Licensing

ApiMind Server 0.1.0 is source-available under the Business Source License
1.1 (`BUSL-1.1`) in [`LICENSE`](LICENSE). BUSL-1.1 is not an Open Source
license. Commercial licensing is also available from the Licensor.

## Use matrix

| Scenario | License treatment |
| --- | --- |
| Personal learning and research | Permitted |
| Personal, noncommercial, self-hosted production use | Permitted by the Additional Use Grant |
| Organization evaluation, development, testing, internal CI, and non-production proof-of-concept | Permitted as non-production use |
| Organization production use | Commercial license required |
| Customer deployment or delivery | Commercial license required |
| Managed hosting, SaaS, OEM, embedding, white-label, or commercial bundling | Commercial license required |
| Independent client, SDK, plugin, or integration development | Does not by itself require a Server commercial license |

Production Use means using ApiMind Server to operate or support a live service,
business process, customer workload, externally delivered product, or another
environment relied upon for ongoing operational results. An organization
includes companies, partnerships, government bodies, nonprofit organizations,
educational or research institutions, and other organized groups.

This guide explains the intended boundary; [`LICENSE`](LICENSE) controls the
BUSL grant.

## Covered work

Unless identified below as an Apache-2.0 exception or third-party material,
original files in this repository are part of the BUSL-licensed ApiMind Server
work, including the Go runtime, handlers, services, Mock implementation,
MongoDB persistence, authentication, MCP runtime implementation, configuration,
scripts, tests, and Server documentation.

The following public contract artifacts are independently available under
Apache License 2.0:

- `api/openapi/**`
- `api/mcp/**`
- `api/compatibility/**`
- `docs/apimind.api`
- `docs/apis/**`

The Apache-2.0 text is in
[`LICENSES/Apache-2.0.txt`](LICENSES/Apache-2.0.txt). Generated Server
implementation code remains within the BUSL-covered Server work.

Third-party modules, embedded assets, and files carrying their own notices
retain their applicable upstream terms. See
[`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md) and
[`PROVENANCE.md`](PROVENANCE.md).

## Change license

ApiMind Server 0.1.0 changes to Apache License 2.0 on July 23, 2030, or on the
fourth anniversary of its first publicly available BUSL distribution if that
date occurs earlier, as specified by BUSL-1.1.

## Contributions and commercial licensing

Contributions are accepted under [`CLA.md`](CLA.md). Commercial licensing
information and the public contact route are described in
[`COMMERCIAL-LICENSE.md`](COMMERCIAL-LICENSE.md).
