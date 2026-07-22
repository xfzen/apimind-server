# Security Policy

Please report suspected vulnerabilities privately through the repository's GitHub Security Advisory interface. Do not open a public issue containing credentials, exploit details, customer data, or production addresses.

Include the affected version or commit, impact, minimal reproduction, and any suggested mitigation. Use placeholders or reserved domains in examples and remove secrets from logs.

The current security boundary includes:

- MongoDB credentials supplied at runtime, never committed defaults;
- bearer-token authentication required whenever MCP is enabled in production mode;
- local-origin restrictions unless MCP origins are explicitly configured;
- no direct WebUI calls to remote ApiMind, YApi, or business APIs;
- runtime-only Docker images built from host/CI-precompiled binaries.

No response-time or disclosure-date promise is established by this document. Legal and support commitments require separate approval.
