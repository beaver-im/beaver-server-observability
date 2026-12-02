# 🤝 Contributing to Beaver Server Observability

Thank you for your interest in contributing to **beaver-server-observability**! This guide covers repository setup, engineering conventions, and the pull request workflow.

## 📋 Table of Contents

- [Code of Conduct](#code-of-conduct)
- [How Can I Contribute?](#how-can-i-contribute)
- [Development Setup](#development-setup)
- [Coding Standards](#coding-standards)
- [Commit Guidelines](#commit-guidelines)
- [Pull Request Process](#pull-request-process)
- [Getting Help](#getting-help)

## 📜 Code of Conduct

By participating in this project, you agree to uphold a respectful, collaborative, constructive, and professional community environment.

## 🎯 How Can I Contribute?

### 🐛 Reporting Bugs

Check existing issues first to avoid duplicates, then open an issue with reproduction steps, expected vs. actual behavior, Go/OpenSearch/Vector environment details, and redacted logs.

### 💡 Suggesting Enhancements

Open an issue describing the problem statement, proposed solution, and impact on `observability_api` contracts or the `beaver-logs` index schema.

### 🔧 Code Contributions

1. **Fork** `https://github.com/beaver-im/beaver-server-observability`
2. **Create** a feature branch (`git checkout -b feature/your-feature`)
3. **Implement** and verify your changes
4. **Submit** a pull request

## 🛠️ Development Setup

### Prerequisites

- Go >= 1.26 (pinned in [go.mod](go.mod): `1.26.8`)
- `goctl` (matching go-zero `v1.7.4`)
- OpenSearch (backing the `beaver-logs` index)
- ETCD >= 3.5 (for `observability_api` registration & gateway discovery)
- Docker / Vector (for container stdout log collection)

### Local Development

```bash
# 1. Clone your fork
git clone https://github.com/YOUR_USERNAME/beaver-server-observability.git
cd beaver-server-observability

# 2. Add upstream remote
git remote add upstream https://github.com/beaver-im/beaver-server-observability.git

# 3. Install dependencies & build
go mod tidy
go build ./...
go test ./...
```

## 📝 Coding Standards

- **Go Style**: Follow [Effective Go](https://golang.org/doc/effective_go.html), format with `gofmt`, and check with `go vet ./...`.
- **Contract-First**: `.api` files under `app/observability/observability_api/` are the source of truth:
  ```bash
  cd app/observability/observability_api
  goctl api validate --api observability_api.api
  goctl api go --api observability_api.api --dir . --home ../../../template
  ```
- **Copyright Header**: Keep the MIT license header (`SPDX-License-Identifier: MIT`) on Go source files.
- **Schema & Surface Hygiene**: Keep `log_public` strictly allowlisted (`clientLogFields`) to avoid unbounded OpenSearch mapping growth; keep `query_logs` behind `JwtS2s`.

## 📝 Commit Guidelines

We follow [Conventional Commits](https://www.conventionalcommits.org/):

```text
<type>[optional scope]: <description>
```

Common types: `feat`, `fix`, `docs`, `style`, `refactor`, `perf`, `test`, `chore`.

## 🔄 Pull Request Process

1. Rebase onto `upstream/main`:
   ```bash
   git fetch upstream
   git rebase upstream/main
   ```
2. Run checks:
   ```bash
   gofmt -s -w .
   go vet ./...
   go test ./...
   ```
3. Update `.api` definitions, generated code, `README.md`, and `README_EN.md` when contracts or index fields change.

## 🆘 Getting Help

- **Issues**: [GitHub Issues](https://github.com/beaver-im/beaver-server-observability/issues)
- **Email**: [751135385@qq.com](mailto:751135385@qq.com)
- **QQ Group**: [1013328597](https://qm.qq.com/q/82rbf7QBzO)
