# Deploy

After the pipeline completes (QE sign-off), deploy immediately with:

- **Docker Compose** — local / staging: `docker compose up -d`
- **Kubernetes** — production: `kubectl apply -f k8s/`

## Files

- `docker-compose.yml.template` — copy to `docker-compose.yml`, adjust image/env
- `k8s/deployment.yaml.template` — Deployment
- `k8s/service.yaml.template` — Service
- `k8s/ingress.yaml.template` — Ingress (optional)
