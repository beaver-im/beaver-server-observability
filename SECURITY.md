# 🔒 Security Policy

## Supported Versions

| Version | Supported |
| ------- | --------- |
| 1.0.x   | :white_check_mark: |

## Reporting a Vulnerability

We take security vulnerabilities in **beaver-server-observability** seriously. If you discover a security issue, please report it privately instead of opening a public issue.

### 🚨 Immediate Actions

1. **DO NOT** create a public GitHub issue for the vulnerability
2. **DO NOT** discuss exploit details in public forums or social media
3. **DO** report it privately to our security team

### 📧 How to Report

- **Email**: [751135385@qq.com](mailto:751135385@qq.com)
- **Subject**: `[SECURITY] beaver-server-observability Vulnerability Report`
- **Alternative Contact**: [QQ Group 1013328597](https://qm.qq.com/q/82rbf7QBzO) (private message to maintainer)

### 📋 Vulnerability Report Template

```markdown
## Vulnerability Report

**Title**: [Brief description of the vulnerability]
**Severity**: [Critical / High / Medium / Low]
**Component**: [e.g. observability_api / log_public / OpenSearch / Vector]
**Description**: [Detailed description]
**Steps to Reproduce**:
1. ...
2. ...
**Expected vs Actual Behavior**: ...
**Environment**:
- Go Version: [e.g. 1.26.8]
- OS / Container: ...
**Impact**: [Potential impact]
**Suggested Fix**: [Optional]
```

## 🔍 Security Practices in This Repository

- **Surface Separation**: `query_logs` is restricted to east-west `JwtS2s` machine tokens (`observability:internal`); public `log_public/v1/report` enforces a strict field allowlist (`clientLogFields`), batch cap (`BulkMaxDocs = 500`), and never accepts arbitrary dynamic OpenSearch mapping keys.
- **Sensitive Data Hygiene**: Never log or report tokens, passwords, raw headers, or unredacted chat content.
- **Production Deployment**: Enable OpenSearch Basic Auth / TLS and rotate placeholder `S2S.Secret` and credentials in `deploy/` before production deployment.

## 🔄 Response Timeline

1. **Initial Response**: Within 24–48 hours
2. **Assessment**: 1–3 business days
3. **Fix & Release**: Coordinated disclosure after a patch is available
