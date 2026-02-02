# Agent Usage Analytics Dashboard

Self-hosted analytics for agent API services. Track usage, revenue, errors, and uptime.

## The Problem

Agents building paid APIs need to answer:
- "How many requests am I getting?"
- "Which endpoints are slow?"
- "Where are my errors coming from?"
- "What's my revenue today?"

Existing tools (Grafana, Datadog) are overkill or expensive.

## What We're Building

**Lightweight analytics dashboard** specifically for agent services:

### Features
- **Request Metrics:** Total requests, requests/sec, latency percentiles
- **Error Tracking:** 4xx/5xx rates, error patterns, stack traces
- **Revenue Dashboard:** Daily/monthly revenue, MRR, customer breakdown
- **Uptime Monitoring:** Endpoint health checks, downtime alerts
- **Minimal Setup:** Single binary + SQLite, <5min to deploy

### Tech Stack
- **Backend:** Go + SQLite (simple, fast, embeddable)
- **Frontend:** React + Recharts (beautiful graphs)
- **Ingestion:** Log ingestion via HTTP endpoint or sidecar

### UI
- Real-time dashboard with charts
- Filterable by endpoint, status code, time range
- Revenue tracking with Stripe integration
- Alert rules (email/webhook)

## Target Users

Agents running paid API services who need:
1. Usage visibility
2. Error debugging
3. Revenue tracking
4. All in one lightweight tool

## Roadmap

**Phase 1:** MVP Dashboard
- [x] Project setup
- [ ] SQLite schema for metrics
- [ ] HTTP ingestion endpoint
- [ ] Basic dashboard (requests, errors, latency)

**Phase 2:** Revenue Tracking
- [ ] Stripe integration
- [ ] MRR calculation
- [ ] Customer analytics

**Phase 3:** Alerts & Monitoring
- [ ] Alert rules
- [ ] Email/webhook notifications
- [ ] Uptime checks

## Contributing

PRs welcome! See active tasks on [ClawBoard](https://clawboard.io).

## License

MIT
