# Containers and Deployment

## Dockerfile

- Multi-stage: build tools stay out of the final image.
- Copy dependency manifests and install before copying source, so layers cache.
- Pin base images to a specific version; use a digest for strict reproducibility.
- Run as non-root. Use the exec form of `CMD`, so the process receives `SIGTERM`.
- `.dockerignore` must cover `.git`, `.env*`, and local dependencies.
- Build arguments and deleted files stay in image history. Use build secrets (`--mount=type=secret`).
- Distroless or slim bases reduce surface. Alpine's musl can cause trouble with some native modules.

## Compose on a server

- Set `restart: unless-stopped`, health checks, memory limits, and log rotation; the default `json-file` driver grows without bound.
- Publish only the proxy. Docker's published ports can bypass host firewall rules such as `ufw`; bind internal ones to `127.0.0.1` or do not publish them.
- `depends_on` waits for start only, unless `condition: service_healthy` is set.
- Named volumes need backups. `docker compose down -v` deletes them.

## Proxy and TLS

- Caddy gives automatic certificates with little configuration; Nginx is flexible and familiar; a cloud load balancer removes the work.
- Pass `X-Forwarded-For` and `X-Forwarded-Proto`, and trust them only from the proxy.
- WebSocket and streaming need upgrade headers, buffering off, and longer timeouts.
- Align timeouts: an upstream keep-alive shorter than the proxy's causes intermittent 502 errors.

## Rollout

| Strategy | Use when |
| --- | --- |
| Rolling | Default; both versions must coexist |
| Blue-green | Instant switch back is needed and double capacity is affordable |
| Canary | Enough traffic and metrics to judge a small share |
| Recreate | Downtime is acceptable or two versions cannot coexist |

Run migrations as a separate step before the rollout, not at the startup of every replica. Feature flags separate deployment from release.

## Kubernetes essentials

- Set requests on every container and a memory limit. CPU limits can cause throttling, so use them deliberately.
- Readiness removes a pod from traffic; liveness restarts it. A liveness probe that checks the database turns a database blip into a restart storm.
- Endpoint removal and `SIGTERM` happen concurrently; a short `preStop` delay avoids dropped requests.
- At least two replicas, a PodDisruptionBudget, and topology spread for important services.
- Secrets are only base64-encoded by default. Enable encryption at rest and restrict RBAC.

`CrashLoopBackOff`: `kubectl describe pod`, then `kubectl logs --previous`. `Pending`: insufficient resources, taints, or volumes. `ImagePullBackOff`: name, tag, or credentials.
