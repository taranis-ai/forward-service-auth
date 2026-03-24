# forward-service-auth

Minimal Go auth sidecar for header-based request authorization.

It exposes two endpoints:

- `GET /auth`: returns `200 ok` when `Authorization` matches `Bearer $API_KEY`, otherwise `401 unauthorized`
- `GET /healthz`: returns `200 ok`

The service is intended for reverse-proxy `auth_request` style deployments where another component forwards the incoming `Authorization` header and uses the response status as the authorization decision.

## Configuration

| Variable | Required | Default | Description |
| --- | --- | --- | --- |
| `API_KEY` | yes | none | Expected bearer token value |
| `LISTEN_ADDR` | no | `:8080` | HTTP listen address |
| `DEBUG_REQUEST_LOG` | no | `false` | Log whether each `/auth` request succeeded or failed |

## Local development

Requirements:

- Go 1.26.1+

Run locally:

```bash
export API_KEY=replace-me
export DEBUG_REQUEST_LOG=true
go run .
```

Test:

```bash
go test ./...
```

Example requests:

```bash
curl -i http://127.0.0.1:8080/healthz
curl -i -H "Authorization: Bearer replace-me" http://127.0.0.1:8080/auth
curl -i -H "Authorization: Bearer wrong" http://127.0.0.1:8080/auth
```

## Container build

Build with Docker or Podman:

```bash
podman build -t ghcr.io/taranis-ai/forward-service-auth:dev -f Containerfile .
```

Run:

```bash
podman run --rm -p 8080:8080 \
  -e API_KEY=replace-me \
  ghcr.io/taranis-ai/forward-service-auth:dev
```

The runtime image uses distroless `static-debian13:nonroot`. The builder stage uses Go 1.26.1.

## GitHub Actions publishing

The repository includes a workflow at `.github/workflows/container.yml` that:

- runs Go tests
- builds a multi-arch image for `linux/amd64` and `linux/arm64`
- publishes to `ghcr.io/taranis-ai/forward-service-auth`
- tags images with branch names, git tags, commit SHA, and `latest` on the default branch

For publishing to succeed, the repository must allow GitHub Actions to write packages using `GITHUB_TOKEN`.
