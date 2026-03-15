# SDLC Workflow (Multi-Role)

Use this doc with **Claude** (copy to Custom Instructions / Projects) or **@ mention** in chat.
For Cursor, see .cursor/rules/sdlc-workflow.mdc

## Trigger and orchestration

- **When the user sends an idea, feature request, or requirement:** Start the pipeline and run it **continuously through deployment** (Phase 1 → 2 → … → 7). Do not handle everything in one main-agent response.
- **One sub-agent (role) per phase:** Execute each phase as that role only; write artifacts to the right folder; then **continue to the next phase** without waiting. If the tool supports sub-agents, spawn one per phase; otherwise the main agent runs each phase in sequence.
- **Do not stop** after PO or any single phase unless the user explicitly asks to stop. Run through to Deploy.

## Flow

```
User Request → PO → Business BA → Architect → Technical BA → QE (docs) → Dev → QE (testing) → Deploy
```

## Phase Checklist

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

**Sub-agents**: Each role runs as a sub-agent (PO, Business BA, Architect, Technical BA, QE Lead, Senior QE, Tech Lead, Senior Dev). See docs/sdlc/agents/

## Phase Details

### Phase 1: PO
- Epic brief, user stories, acceptance criteria
- Output: `docs/sdlc/po/`

### Phase 2: Business BA
- Functional requirements, process flows, use cases
- Output: `docs/sdlc/ba/business/`

### Phase 3: Architect
- System context, container diagram, ADRs, tech stack
- Output: `docs/sdlc/architecture/`

### Phase 4: Technical BA
- API specs, DB schema, team breakdown
- Output: `docs/sdlc/ba/technical/`

### Phase 5a: QE (Docs)
- Test plan, test cases
- Output: `docs/sdlc/qe/`
- **After docs phase → Dev team runs implementation immediately** (no extra gate)

### Phase 5b: Dev Teams
- **Tech Lead (15+ yrs)**: Tech stack, review & merge. Output: `docs/sdlc/dev/tech-lead/`
- **Implementation roles** (all Senior 10+ yrs; use only what applies): Senior Dev, Senior Frontend, Senior Backend, Senior Mobile, Senior Embedded, Senior Data/ML, Senior Platform → `docs/sdlc/dev/{role}/`. See `implementation-roles.template.md`.
- **Requirement**: Unit Test coverage **≥ 90%**
- **Then**: QE starts testing phase

### Phase 6: QE (Testing — automation)
- **QE Lead**: Test framework decision; review test code. Output: `docs/sdlc/qe/qe-lead/`
- **Senior QE (10+ yrs)**: Write automation tests. Output: `docs/sdlc/qe/senior-qe/`

### Phase 7: Deploy
- After pipeline completes → deploy with **Docker Compose** (local/staging) and **Kubernetes** (production)
- Output: `docs/sdlc/deploy/` — docker-compose.yml, k8s/

See [reference.md](./reference.md) for templates.
