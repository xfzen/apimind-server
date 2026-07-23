# ApiMind Server

[中文](README.md)

## Overview

ApiMind Server is the Headless, API-first Runtime Core of ApiMind. This
standalone Go service provides YApi-compatible HTTP APIs, HTTP Mock,
collection execution, and MCP-over-HTTP tools for Web, Skills, automation,
and third-party clients through public contracts.

MongoDB is the only implemented persistence backend. PostgreSQL, TCP,
WebSocket, MQTT, gRPC, generalized Proxy, Scenario, E2E, Replay, and External
Handler capabilities are Roadmap directions, not current runtime features.

## Current capabilities

- YApi-compatible project, interface, document, and collection HTTP APIs;
- HTTP Mock and collection execution flows;
- MCP HTTP transport and a versioned tool manifest;
- an OpenAPI 3.0.3 contract snapshot;
- MongoDB persistence.

The current HTTP compatibility routes are under `/api/*`. The `v1` in
`api/openapi/v1/` and `api/mcp/v1/` versions contract artifacts; it does not
mean that `/api/v1/*` routes exist. See the
[API versioning and compatibility policy](API-VERSIONING.en.md).

## YApi compatibility

ApiMind Server is not a port of the YApi Node.js backend. It is an
independently implemented Go service with a compatibility layer for the main
protocols and data model used by YApi Web, allowing ApiMind Web, existing
YApi-style clients, and data to migrate incrementally to ApiMind.

| Compatibility area | Current approach |
| --- | --- |
| HTTP routes | Retains the main `/api/*` and `/mock/*` paths, HTTP methods, parameters, and response conventions |
| Response format | Retains `errcode`, `errmsg`, and `data`; successful Mock requests return the Mock body directly |
| Login sessions | Retains the `_yapi_token` and `_yapi_uid` cookies and related password and session conventions |
| MongoDB data | Retains the main collections, BSON fields, numeric IDs, indexes, and `identitycounters` |
| Web and Mock | Supports the main flows used by the current ApiMind Web and the main MockJS and JSON Schema usage patterns |

"YApi-compatible" does not mean coverage of every historical API, arbitrary
Node.js third-party plugins, or every deployment configuration, and it is not
a promise that every YApi installation can be replaced without migration.
The currently supported surface is defined by the
[compatibility route manifest](api/compatibility/v1/routes.yaml),
[API versioning and compatibility policy](API-VERSIONING.en.md), and
[YApi API completeness matrix](docs/audits/yapi-api-completeness-matrix.md).

## Requirements

- Go 1.25.12;
- Docker, only for the official MongoDB 7.0.37 image;
- MongoDB 7.0.37;
- `goctl` is needed only to regenerate contracts, not to start the Server.

## Quick Start

Start the official MongoDB 7.0.37 image by immutable digest in one terminal:

```bash
docker run --name apimind-mongo -d \
  -p 127.0.0.1:27017:27017 \
  mongo@sha256:340c1c56fb10e95cf79ff547f8664b96bc6ead9909bc355238cbf865a9695a6f \
  --bind_ip_all
```

Start the Server from source in a second terminal:

```bash
go run ./api -f etc/apimind.local.yaml
```

Verify the service:

```bash
curl http://127.0.0.1:8888/api/ping
```

The local configuration listens only on `127.0.0.1:8888`, permits
registration, disables MCP, and contains no default username or password.

### First sign-in and default user

The standalone Server has no universal built-in username or password. The
source Quick Start above uses
[`etc/apimind.local.yaml`](etc/apimind.local.yaml); register the first account
through Web.

To provision an account explicitly during deployment, set:

```bash
export APIMIND_DEFAULT_USER_ENABLED=true
export APIMIND_DEFAULT_USERNAME=admin@example.com
export APIMIND_DEFAULT_PASSWORD='<set-a-strong-password>'
```

Both username and password are required when provisioning is enabled. Never
put real passwords in committed configuration. The Compose Quick Start in the
unified `xfzen/apimind` repository reads these three settings from its root
`.env`; its local example values are documented in that repository's
`.env.example`.

## Configuration

- Local source Quick Start: [`etc/apimind.local.yaml`](etc/apimind.local.yaml)
- General example: [`etc/apimind.yaml`](etc/apimind.yaml)
- Container runtime configuration: [`etc/apimind.docker.yaml`](etc/apimind.docker.yaml)
- Environment overrides: [`config/load.go`](config/load.go)

Production mode requires bearer-token authentication whenever MCP is enabled.
Do not commit MongoDB, MCP, or default-user credentials.

## Documentation

- [Documentation index](docs/README.en.md)
- [API versioning and compatibility](API-VERSIONING.en.md)
- [go-zero API contract source](docs/apimind.api)
- [OpenAPI 3.0.3 snapshot](api/openapi/v1/openapi.yaml)
- [MCP transport](api/mcp/v1/transport.yaml)
- [MCP tools](api/mcp/v1/tools.json)
- [Security policy](SECURITY.md)
- [Provenance](PROVENANCE.md)
- [Licensing status](LICENSING.md)

## Development and verification

```bash
make generate
make test
make build
make verify
```

`make build` and Go tests run on the host. The Dockerfile only packages the
host-built `dist/apimind-server`; it does not download dependencies, run tests,
or compile inside Docker.

## Security

Report vulnerabilities privately through the repository's GitHub Security
Advisories. Do not put credentials, exploit details, customer data, or
production addresses in a public issue. See [SECURITY.md](SECURITY.md).

## License

ApiMind Server 0.1.0 is source-available under the
[Business Source License 1.1](LICENSE), with commercial licensing available.
BUSL-1.1 is not an Open Source license as defined by the OSI.

Personal, learning, research, evaluation, development, and testing use, plus
personal noncommercial self-hosted production use, are permitted under BUSL.
Organization production, customer delivery, managed hosting, SaaS, OEM,
embedding, and white-label use require commercial licensing. See
[LICENSING.md](LICENSING.md) for the complete boundary, Apache-2.0 contract
exceptions, and third-party terms.
