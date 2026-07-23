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

## Requirements

- Go 1.25.12;
- Docker, only for the official MongoDB 8.0.26 image;
- MongoDB 8.0.26;
- `goctl` is needed only to regenerate contracts, not to start the Server.

MongoDB currently warns that MongoDB 8.0 is incompatible with Linux kernel
6.19 and newer. Until MongoDB publishes a patched version, use a Docker VM or
host with Linux 6.18 or earlier; do not bypass MongoDB's startup protection.
The restriction also applies to Docker images.

## Quick Start

Start the official MongoDB 8.0.26 image by immutable digest in one terminal:

```bash
docker run --name apimind-mongo -d \
  -p 127.0.0.1:27017:27017 \
  mongo@sha256:3ce3de7f40e914034b03b7dec654005ab54f7dc8306937e44ec6760d9e9409a1 \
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

> Publication blocker: source-rights confirmation and independent legal review
> are not complete.

`LICENSE-BUSL-1.1.template.md`, `LICENSING.md`, `COMMERCIAL-LICENSE.md`, and
`CLA.md` are non-effective review drafts. They grant no new repository-wide
rights. Do not claim that this repository is licensed under BUSL-1.1 before
legal approval. Existing file notices and third-party terms continue to apply.
