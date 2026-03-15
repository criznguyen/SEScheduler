---
name: sdlc-workflow
description: Multi-role SDLC workflow from user requirements through PO, Business BA, Architect, Technical BA, Dev teams, and QE. Use when user sends an idea, feature request, or requirement — trigger full pipeline through deployment. Use when user mentions SDLC, requirements, PO, BA, Architect, technical spec, phased development, or handoff between roles.
---

# SDLC Workflow (Multi-Role)

Sequential workflow; **each role runs as a sub-agent**. Each phase produces docs/artifacts for the next. After completion → deploy with **Docker Compose** and **K8s** (docs/sdlc/deploy/).

## Trigger and orchestration (mandatory)

**When the user sends an idea, feature request, or new requirement:**
1. **Do not** handle it with the main agent only. **Trigger the pipeline** and run it **continuously through deployment** (Phase 1 → 2 → … → 7).
2. **Per phase = one sub-agent (one role).** For each phase, act only as that role, produce that phase's outputs into the correct folder, then **continue immediately to the next phase** without waiting for the user.
3. **Run in order:** PO → Business BA → Architect → Technical BA → QE (docs) → Dev → QE (testing) → Deploy. Do not stop after one phase unless the user explicitly asks to stop.
4. If the platform supports **sub-agents**, spawn one sub-agent per phase and pass the previous phase's output as input. If not, the main agent must **simulate** by executing each phase in sequence and writing artifacts to docs/sdlc/... then proceeding.

**Sub-agent specs**: docs/sdlc/agents/

## Flow Overview

```
User Request → PO → Business BA → Architect → Technical BA → QE (docs) → Dev → QE (testing) → Deploy (Docker Compose + K8s)
```

**Determine current phase** before acting. If user sent an idea, assume Phase 0 and start from Phase 1.

---

## Phase 0: User Request / Discovery

**Trigger**: New feature request, bug report, or requirement from stakeholder.
**Output**: Initial request logged, ready for PO.

## Phase 1: PO (Product Owner)

**Role**: Prioritize, clarify business value, create product docs.
**Deliverables**: Epic/Feature brief, user stories, acceptance criteria, priority, dependencies.
**Output**: `docs/sdlc/po/` — **Handoff to Business BA.**

## Phase 2: Business BA (Business Analyst)

**Role**: Break down from business perspective.
**Deliverables**: Business process flows, functional requirements, use cases, glossary.
**Output**: `docs/sdlc/ba/business/` — **Handoff to Architect.**

## Phase 3: Architect

**Role**: Design system architecture and technology choices.
**Deliverables**: System context, container diagram, ADRs, tech stack, cross-cutting concerns.
**Output**: `docs/sdlc/architecture/` — **Handoff to Technical BA.**

## Phase 4: Technical BA

**Role**: Translate business + architecture into implementable specs.
**Deliverables**: API specs, DB schema, team breakdown, acceptance criteria per ticket.
**Output**: `docs/sdlc/ba/technical/` — **Handoff to QE + Dev.**

## Phase 5a: QE (Docs phase)

**Role**: Create test plan, test cases before Dev implements.
**Deliverables**: Test plan, test cases.
**Output**: `docs/sdlc/qe/` — After docs phase → **Dev team runs implementation immediately** (no extra gate).

## Phase 5b: Dev Teams

**Trigger**: After docs are done (Technical BA + QE docs). **Dev runs implementation immediately.**

**Roles** (vary by project — use only what applies; see `docs/sdlc/dev/implementation-roles.template.md`). All implementation roles are **Senior (10+ yrs)**:
- **Tech Lead (15+ yrs)**: Tech stack, review & merge. Docs: `docs/sdlc/dev/tech-lead/`
- **Senior Developer (10+ yrs)**: Implement per spec (generic). Docs: `docs/sdlc/dev/senior-developer/`
- **Senior Frontend (10+ yrs)**: Web UI. Docs: `docs/sdlc/dev/frontend/`
- **Senior Backend (10+ yrs)**: API, services. Docs: `docs/sdlc/dev/backend/`
- **Senior Mobile (10+ yrs)**: iOS/Android/cross-platform. Docs: `docs/sdlc/dev/mobile/`
- **Senior Embedded (10+ yrs)**: Firmware, IoT. Docs: `docs/sdlc/dev/embedded/`
- **Senior Data/ML (10+ yrs)**: ETL, models. Docs: `docs/sdlc/dev/data-ml/`
- **Senior Platform (10+ yrs)**: Infra, CI/CD. Docs: `docs/sdlc/dev/platform/`

**Requirements**: Unit Test coverage **≥ 90%**.

**Output**: Code + unit tests. **Handoff to QE (testing).**

## Phase 6: QE (Testing phase — automation)

**Trigger**: After Dev completes unit tests.
**Role**: Write and run **automation tests**, sign-off.

**Roles**:
- **QE Lead**: Decide test framework; review test code. Docs: `docs/sdlc/qe/qe-lead/`
- **Senior QE (10+ yrs)**: Write automation tests. Docs: `docs/sdlc/qe/senior-qe/`

**Output**: Automation tests, test report. **Handoff to Deploy.**

## Phase 7: Deploy

**Trigger**: After QE sign-off.
**Role**: Deploy with **Docker Compose** (local/staging) and **Kubernetes** (production).
**Output**: `docs/sdlc/deploy/` — docker-compose.yml, k8s manifests. Deploy right after pipeline completes.

## Quick Phase Checklist

| Phase | Role | Key Output |
|-------|------|------------|
| 0 | Discovery | Raw request |
| 1 | PO | PRD, user stories |
| 2 | Business BA | FRS, process flows |
| 3 | Architect | ADRs, system diagrams |
| 4 | Technical BA | API specs, tech breakdown |
| 5a | QE (docs) | Test plan, test cases |
| 5b | Dev | Code, unit tests (≥90%) |
| 6 | QE (testing) | QE Lead + Senior QE, automation, sign-off |
| 7 | Deploy | Docker Compose + K8s |

**Sub-agents**: Each role = one sub-agent (PO, Business BA, Architect, Technical BA, QE Lead, Senior QE, Tech Lead, Senior Dev). See docs/sdlc/agents/
See reference.md for templates.
