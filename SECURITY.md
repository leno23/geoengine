# Security Policy

## Supported Versions

| Version | Supported |
|---------|-----------|
| 1.x     | Yes       |
| 0.x     | No        |

## Reporting Vulnerabilities

Please report security issues to security@tile38.io. Do not open public issues for undisclosed vulnerabilities.

Response timeline:
- Acknowledgment within 48 hours
- Initial assessment within 5 business days
- Patch release within 30 days for critical issues

## Security Measures

- All dependencies scanned with Nancy on every PR
- Secrets scanned with TruffleHog on every commit
- CodeQL static analysis runs weekly
- Container images run as non-root with read-only root filesystems
- TLS 1.3 enforced in production; no plaintext HTTP endpoints exposed externally
