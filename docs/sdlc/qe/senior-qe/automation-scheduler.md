# Automation: Scheduler API & Worker

## Scope
- API contract tests (jobs CRUD, runs list, health)
- SME path: 1 API key, no tenant

## Prerequisites
- API running (e.g. `go run ./cmd/api` or Docker)
- DATABASE_URL, API_KEY set
- Worker running for execution tests

## Manual / curl (smoke)

```bash
API=http://localhost:8080
KEY=my-secret

# Health
curl -s $API/health
curl -s $API/ready

# Create job
curl -s -X POST $API/api/v1/jobs \
  -H "X-API-Key: $KEY" \
  -H "Content-Type: application/json" \
  -d '{"name":"test","schedule":"*/5 * * * *","schedule_type":"cron","timezone":"UTC","handler":{"type":"http","url":"https://httpbin.org/post","method":"POST"}}'

# List jobs
curl -s $API/api/v1/jobs -H "X-API-Key: $KEY"

# List runs (after worker has run)
curl -s $API/api/v1/runs -H "X-API-Key: $KEY"
```

## Go integration tests (optional)
- Use `net/http/httptest` and a test DB (testcontainers or SQLite if adapter added).
- See test plan: `docs/sdlc/qe/test-plan-scheduler-event-bus.md` and test cases: `docs/sdlc/qe/test-cases-scheduler-event-bus.md`.

## Sign-off
- [ ] TC-SCH-001 (Create job) passes
- [ ] TC-HA-002 (Health OK) passes
- [ ] TC-SEC-001 (401 without key) passes
- [ ] Worker executes job and run is recorded (TC-SCH-005)
