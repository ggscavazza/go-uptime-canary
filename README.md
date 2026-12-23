<div align="center">

# `go-uptime-canary` — Synthetic HTTP/TLS Uptime Monitor (Go + SSE PWA)

**Concurrent Goroutine Probes · TLS Expiry Tracking · Live SSE Stream · Installable PWA Status Page**

[![CI](https://img.shields.io/badge/CI-GitHub%20Actions-2088FF?style=flat-square&logo=githubactions&logoColor=white)](./.github/workflows/ci.yml)
[![Go](https://img.shields.io/badge/Go-1.23%2B-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go.dev/)

</div>

---

## 🇺🇸 English
Zero-dependency Go synthetic monitor probing HTTP status, latency, and TLS certificate expiration concurrently via goroutines and streaming results over **SSE** to an installable PWA status page.

```bash
go test -race ./...
go run ./cmd/canary   # http://localhost:8091
```

## 🇵🇹/🇧🇷 Português
Monitor sintético em Go puro que verifica status HTTP, latência e expiração de certificados TLS em paralelo via *goroutines*, transmitindo via **SSE** para um painel PWA instalável.

```bash
go test -race ./...
go run ./cmd/canary   # http://localhost:8091
```
