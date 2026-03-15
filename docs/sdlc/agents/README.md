# Sub-Agents

Every role in the SDLC runs as a **sub-agent**. Each phase is assigned to a corresponding sub-agent.

| Role | Sub-agent | Input | Output |
|------|-----------|--------|--------|
| PO | po | User request | docs/sdlc/po/ |
| Business BA | business-ba | docs/sdlc/po/ | docs/sdlc/ba/business/ |
| Architect | architect | docs/sdlc/ba/business/ | docs/sdlc/architecture/ |
| Technical BA | technical-ba | docs/sdlc/architecture/ | docs/sdlc/ba/technical/ |
| QE (docs) | qe-docs | docs/sdlc/ba/technical/ | docs/sdlc/qe/ (test plan) |
| Tech Lead | tech-lead | Technical spec | Review, merge, docs/sdlc/dev/tech-lead/ |
| Senior Dev | senior-dev | Spec + test plan | After docs → run implementation immediately. Code, unit tests (≥90%) |
| Senior Frontend | frontend | UI spec, API contract | Web UI, docs/sdlc/dev/frontend/ |
| Senior Backend | backend | API spec, DB schema | API, services, docs/sdlc/dev/backend/ |
| Senior Mobile | mobile | API contract, design | App (iOS/Android), docs/sdlc/dev/mobile/ |
| Senior Embedded | embedded | HW/spec, interfaces | Firmware, IoT, docs/sdlc/dev/embedded/ |
| Senior Data/ML | data-ml | Data spec, models | ETL, models, docs/sdlc/dev/data-ml/ |
| Senior Platform | platform | Infra spec | CI/CD, observability, docs/sdlc/dev/platform/ |
| QE Lead | qe-lead | Test plan | Test framework, review, docs/sdlc/qe/qe-lead/ |
| Senior QE | senior-qe | Test plan + framework | Automation tests, docs/sdlc/qe/senior-qe/ |
| Deploy | deploy | QE sign-off | Docker Compose + K8s, docs/sdlc/deploy/ |

Orchestrator: run each sub-agent in order; hand off output → input of the next sub-agent.

**Trigger:** On user idea/request, run the full pipeline (see docs/sdlc/ORCHESTRATION.md). Do not run the whole flow as the main agent only; do not stop after one phase until Deploy unless the user asks.
