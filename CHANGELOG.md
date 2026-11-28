# 📝 Changelog

All notable changes to **beaver-server-observability** will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- Complete open-source documentation (`README_EN.md`, `LICENSE`, `LEGAL.md`, `CONTRIBUTING.md`, `SECURITY.md`, `CHANGELOG.md`) and `.gitignore`

## [3.0.4] - 2026-11-28

### Added
- Standalone `observability_api` (`:22800`) for client log ingestion (`log_public/v1/report`) and east-west S2S log querying (`log/v1/query_logs`)
- Unified `beaver-logs` OpenSearch index with Vector stdout collection (`source=server`) and strict client field allowlist
- OpenSearch circuit breaker and Docker Compose deployment manifests
