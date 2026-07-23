# API Versioning and Compatibility Policy

[中文](API-VERSIONING.md)

## Current contracts

ApiMind Server currently exposes YApi-compatible HTTP routes under `/api/*`.
The `v1` in the following directories is the major version of a contract
artifact, not a URL prefix:

- `api/openapi/v1/openapi.yaml`: the OpenAPI 3.0.3 snapshot;
- `api/mcp/v1/transport.yaml`: the MCP HTTP transport;
- `api/mcp/v1/tools.json`: the MCP tool manifest;
- `api/compatibility/v1/routes.yaml`: the YApi HTTP compatibility route list.

This repository does not currently implement `/api/v1/*`, `/internal/*`, or
`/admin/internal/*` route layers.

## Compatible changes

Within one contract major, prefer changes that do not break existing clients,
such as adding optional fields, adding endpoints, or extending enum handling.
Clients should tolerate unknown response fields.

Removing or renaming fields, changing field meaning, restricting previously
valid input, changing authentication, changing status-code semantics, or
removing an endpoint are potentially breaking changes.

## Deprecation and breaking changes

A potentially breaking change must first be marked deprecated in the contract
and migration notes, with a replacement path. An actual breaking change
requires a new contract major and must not silently overwrite the current `v1`
artifacts.

This publication does not promise a fixed deprecation window or long-term
support period. Those timelines require a separately published release and
support policy.

## Future projects

OpenAPI 3.1/3.2, generated SDKs, Arazzo import/export, and public/internal/admin
API route separation require separate design, implementation, migration notes,
and compatibility tests. They are not current capabilities and this policy
does not promise delivery dates.
