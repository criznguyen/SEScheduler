## SDLC Workflow

**Trigger:** When the user sends an **idea**, **feature request**, or **requirement**, run the full pipeline (Phase 1 → 7) in sequence. One role (sub-agent) per phase; produce outputs then continue to the next. Do not stop after one phase until deployment unless the user asks to stop.

When working on requirements, features, or handoffs, follow these phases:

1. **PO** — PRD, user stories → docs/sdlc/po/
2. **Business BA** — FRS, process flows → docs/sdlc/ba/business/
3. **Architect** — ADRs, diagrams → docs/sdlc/architecture/
4. **Technical BA** — API specs, team breakdown → docs/sdlc/ba/technical/
5. **QE (docs)** — Test plan, test cases → docs/sdlc/qe/
6. **Dev** — After docs phase → **run implementation immediately**. Tech Lead + Senior Dev → docs/sdlc/dev/{role}/
7. **QE (testing)** — QE Lead + Senior QE (automation)
8. **Deploy** — Docker Compose + K8s → docs/sdlc/deploy/

After the docs phase, the Dev team runs implementation immediately. See docs/sdlc/agents/
