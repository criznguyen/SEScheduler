# SDLC Workflow — Reference

## PO: Epic Brief Template
# Epic: [Name]
## Problem / Success Metrics / User Stories / Acceptance Criteria / Priority

## Business BA: Functional Requirement
FR-001: [Title] — Description, Trigger, Process Flow, Output, Constraints

## Architect: ADR Template
# ADR-001: [Title] — Status, Context, Decision, Consequences

## Technical BA: API Spec
POST /api/v1/[resource] — Purpose, Request, Response, Contract

## QE: Test Case
TC-001: [Scenario] — Precondition, Steps, Expected, Links to AC

## QE Team
- QE Lead: test framework decision, review test code → docs/sdlc/qe/qe-lead/
- Senior QE (10+ yrs): write automation tests → docs/sdlc/qe/senior-qe/

## Dev Team
- Tech Lead (15+ yrs): tech stack, review & merge → docs/sdlc/dev/tech-lead/
- Senior Dev (10+ yrs): implement, Unit Test ≥90% → docs/sdlc/dev/senior-developer/
- By project (all Senior 10+ yrs): Senior Frontend, Backend, Mobile, Embedded, Data/ML, Platform → docs/sdlc/dev/{role}/

## Sub-agents
Each role = sub-agent. See docs/sdlc/agents/

## Deploy
After completion → Docker Compose + K8s. See docs/sdlc/deploy/
