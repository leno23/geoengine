# Changelog

All notable changes to GeoEngine are documented in this file.

## [1.0.0] - 2025-01-15

### Added
- Hexagonal architecture with domain-driven design boundaries
- R-tree and geohash dual-index spatial queries
- HTTP/gRPC interface adapters with structured logging
- Prometheus metrics export for operational dashboards
- Comprehensive test suite (unit, integration, benchmarks)
- CI/CD pipelines with security scanning (Nancy, TruffleHog, CodeQL)
- Kubernetes deployment manifests with non-root security contexts
- WAL persistence with snapshot recovery

### Changed
- Migrated from monolithic server to layered clean architecture
- Replaced ad-hoc configuration with Viper-based structured config
- Standardized error handling with domain error types

### Security
- Enforced TLS 1.3 in production configurations
- Added JWT middleware for administrative endpoints
- Implemented secure cookie attributes (HttpOnly, SameSite=Strict)
- Removed all hardcoded credentials; environment-only secret management
