# Pipeline orchestration

## Trigger

When the user sends an **idea**, **feature request**, or **requirement** (e.g. "I want a login page", "We need an API for X"):

1. **Do not** answer with the main agent only (e.g. one reply that does a bit of everything).
2. **Trigger the full pipeline** and run **Phase 1 → 2 → … → 7 in sequence**.
3. **One role (sub-agent) per phase:** For each phase, act only as that role, write outputs to the correct `docs/sdlc/...` folder, then **continue to the next phase** without asking the user to "run next step".
4. **Run through to Deploy.** Do not stop after PO, BA, or Dev unless the user explicitly says to stop.

## How to run (by platform)

- **If the tool has sub-agents:** Spawn one sub-agent per phase; pass previous phase output as input; run in order.
- **If only one agent:** Simulate by executing Phase 1 (PO) → write `docs/sdlc/po/...` → then Phase 2 (Business BA) → … → Phase 7 (Deploy). One continuous run or explicit "Phase 1 done, starting Phase 2" steps.

## Checklist per run

- [ ] Phase 1 PO: artifacts in `docs/sdlc/po/`
- [ ] Phase 2 Business BA: `docs/sdlc/ba/business/`
- [ ] Phase 3 Architect: `docs/sdlc/architecture/`
- [ ] Phase 4 Technical BA: `docs/sdlc/ba/technical/`
- [ ] Phase 5a QE docs: `docs/sdlc/qe/`
- [ ] Phase 5b Dev: code + unit tests, `docs/sdlc/dev/`
- [ ] Phase 6 QE testing: automation, sign-off
- [ ] Phase 7 Deploy: `docs/sdlc/deploy/`, Docker Compose + K8s
