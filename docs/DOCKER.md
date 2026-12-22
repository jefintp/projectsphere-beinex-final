# Docker setup

From the repository root:

```powershell
docker compose up --build
```

Detached:

```powershell
docker compose up --build -d
```

Stop and retain volumes:

```powershell
docker compose down
```

Delete containers and persistent volumes:

```powershell
docker compose down -v
```

## Services

- `postgres`: PostgreSQL 16 with a named data volume.
- `migrate`: one-shot migration executable; waits for PostgreSQL health.
- `backend`: Go API; starts after migration success.
- `frontend`: Angular production build served by Nginx.

The frontend proxies `/api/`, `/health`, and `/openapi.yaml` to `backend`. The API base URL is relative in production,
so browser calls remain same-origin through Nginx.

## Environment

Copy [compose.env.example](../compose.env.example) to an untracked `.env` only if overrides are needed:

```powershell
Copy-Item compose.env.example .env
docker compose --env-file .env up --build
```

Do not commit `.env`. Use strong unique passwords/secrets outside local development.

## Verification

```powershell
docker compose ps
Invoke-RestMethod http://localhost/health
Invoke-WebRequest http://localhost/
docker compose logs migrate
```

The migration service should exit `0`, backend should become healthy, and frontend should return HTTP `200`.
