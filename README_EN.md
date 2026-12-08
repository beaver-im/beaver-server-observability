# Beaver Server Observability — Beaver IM Logging & Observability Service

[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Version](https://img.shields.io/badge/version-3.0.4-blue.svg)](VERSION)
[![Go](https://img.shields.io/badge/go-1.26.8-blue.svg)](https://golang.org/)
[![Go-Zero](https://img.shields.io/badge/Go--Zero-v1.7.4-green.svg)](https://github.com/zeromicro/go-zero)
[![QQ Group](https://img.shields.io/badge/QQ-1013328597%2B-blue.svg)](https://qm.qq.com/q/82rbf7QBzO)

Keeps core `beaver-server` lightweight (`beaverlog` writes only local logx/stdout without MQ or OpenSearch), while providing an independent, optional value-added service for centralized server log collection (Vector) and client log ingestion/querying (`observability_api` + OpenSearch). Core IM works normally without deploying this service.

**Current version: [3.0.4](VERSION)** (see [`VERSION`](VERSION))

[English](README_EN.md) | [中文](README.md)

---

## Scope & Boundaries

| Capability | Owner | Notes |
|------------|-------|-------|
| Server log collection | Vector (Docker) | Collects container stdout with `source=server` into `beaver-logs` |
| Client log ingestion | `observability_api` | Public `log_public` endpoint trims fields by allowlist and writes `beaver-logs` |
| Log querying | `observability_api` | S2S `JwtS2s` endpoint queries `beaver-logs` with optional `source` filter |
| Analytics / tracking | Removed | No `im-platform-logs`, no MQ consumer, no aggregation fields |
| Core repo logging | `beaver-server/utils/beaverlog` | Local output only |

## Processes, Ports & Contracts

| Process | Port | Config |
|---------|-----:|--------|
| `observability_api` | 22800 | `app/observability/observability_api/etc/observability.yaml` |
| Vector | - | `docker/vector/vector.yaml` |

| Method | Path | Auth | Purpose |
|--------|------|------|---------|
| POST | `/beaver-observability/api/observability/machine/v1/token` | `clientId` / `clientSecret` | Exchange for S2S token (`observability:internal`) |
| POST | `/beaver-observability/api/observability/log/v1/query_logs` | `JwtS2s` | Query `beaver-logs` (called by `beaver-server-backend`) |
| POST | `/beaver-observability/api/observability/log_public/v1/report` | Public (via gateway) | Batch ingest client logs (`BulkMaxDocs = 500`) |

- **Single index (`beaver-logs`)**: correlates server (`source=server`) and client (`main` / `render` / `flutter`) logs via `traceId` / `user_id`.
- **Resilience**: malformed items in a batch are dropped individually; OpenSearch trips a 30s circuit breaker after 5 consecutive failures.

## Quick Start & Codegen

```bash
git clone https://github.com/beaver-im/beaver-server-observability.git
cd beaver-server-observability
go mod tidy
go build ./...
go test ./...
```

Regenerate API code:

```bash
cd app/observability/observability_api
goctl api validate --api observability_api.api
goctl api go --api observability_api.api --dir . --home ../../../template
```

Deployment manifests are in `deploy/docker/docker-compose.yaml` (`observability_api` + `vector`); `deploy/k8s/` holds the K8s manifests for `observability_api` (draft; the Vector DaemonSet is not included).

## Documentation & Resources

- [Full Documentation](https://beaver-im.github.io/beaver-docs/)
- [Changelog](CHANGELOG.md) · [Security Policy](SECURITY.md)
- [QQ Group: 1013328597](https://qm.qq.com/q/82rbf7QBzO)

## Related Projects

| Group | Project | Repository | Description |
|-------|---------|------------|-------------|
| Main | beaver-server | [GitHub](https://github.com/beaver-im/beaver-server) | Core backend microservices |
| Clients | beaver-flutter | [GitHub](https://github.com/beaver-im/beaver-flutter) | Mobile client (Flutter) |
| | beaver-desktop | [GitHub](https://github.com/beaver-im/beaver-desktop) | Desktop client (Electron) |
| | beaver-web-manager | [GitHub](https://github.com/beaver-im/beaver-web-manager) | Admin web console |
| | beaver-web-oauth | [GitHub](https://github.com/beaver-im/beaver-web-oauth) | OAuth login portal |
| Server Subrepos | beaver-server-observability | [GitHub](https://github.com/beaver-im/beaver-server-observability) | Logging & observability service (this repo) |
| | beaver-server-ai | [GitHub](https://github.com/beaver-im/beaver-server-ai) | AI Agent service (Python) |
| | beaver-server-backend | [GitHub](https://github.com/beaver-im/beaver-server-backend) | Admin APIs (`admin_api`) |
| | beaver-server-call | [GitHub](https://github.com/beaver-im/beaver-server-call) | Audio/video call service (LiveKit) |
| | beaver-server-online | [GitHub](https://github.com/beaver-im/beaver-server-online) | Online docs (HTTP + Yjs WS) |
| | beaver-server-open | [GitHub](https://github.com/beaver-im/beaver-server-open) | Open platform & bots |
| | beaver-server-social | [GitHub](https://github.com/beaver-im/beaver-server-social) | Circles & moments |

## Contributing

Issues and pull requests are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md).

## License & Legal Disclaimer

Licensed under the [MIT License](LICENSE). See [LICENSE](LICENSE) and [LEGAL.md](LEGAL.md) for attribution and commercial licensing details.

Contact: [751135385@qq.com](mailto:751135385@qq.com)

## Star History

[![Star History Chart](https://api.star-history.com/svg?repos=beaver-im/beaver-server-observability&type=Date)](https://star-history.com/#beaver-im/beaver-server-observability&Date)
