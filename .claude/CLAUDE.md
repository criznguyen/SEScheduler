## SDLC Workflow

**Trigger on idea:** When the user sends an idea, feature request, or requirement, run the pipeline continuously: Phase 1 (PO) → 2 → … → 7 (Deploy). One sub-agent/role per phase; do not handle the whole flow as the main agent only. Do not stop after one phase unless the user asks.

1. **PO** — PRD, user stories → docs/sdlc/po/
2. **Business BA** — FRS, process flows → docs/sdlc/ba/business/
3. **Architect** — ADRs, diagrams → docs/sdlc/architecture/
4. **Technical BA** — API specs, team breakdown → docs/sdlc/ba/technical/
5. **QE (docs)** — Test plan, test cases → docs/sdlc/qe/
6. **Dev** — After docs phase → **run implementation immediately**. Tech Lead + Senior Dev → docs/sdlc/dev/{role}/
7. **QE (testing)** — QE Lead + Senior QE (automation)
8. **Deploy** — Docker Compose + K8s → docs/sdlc/deploy/

After the docs phase (Technical BA + QE docs), the Dev team runs implementation immediately. See docs/sdlc/agents/
