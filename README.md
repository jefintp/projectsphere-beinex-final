# ProjectSphere

ProjectSphere is packaged for local Docker Compose startup.

## Docker startup

From the repository root:

```powershell
docker compose up --build
```

To start in detached mode:

```powershell
docker compose up --build -d
```

The default Compose configuration starts:

- PostgreSQL on host port `5432`
- the Angular frontend through Nginx on `http://localhost`
- the Go API through the frontend Nginx proxy
- a one-shot migration service

No `.env` file is required for the default local-only Compose values. Copy [compose.env.example](compose.env.example) to an untracked `.env` and change values for a configured local deployment:

```powershell
Copy-Item compose.env.example .env
docker compose --env-file .env up --build
```

Do not commit `.env`. The repository ignores `.env` files.

The frontend uses relative `/api` URLs in production and is served by Nginx. Nginx proxies `/api/`, `/health`, and `/openapi.yaml` to the `backend` service.

### Health and application URLs

- Frontend: `http://localhost`
- API health: `http://localhost/health`
- OpenAPI: `http://localhost/openapi.yaml`
- Backend container port `8080` is internal to Compose.

## Migration behavior

The `migrate` service waits for PostgreSQL to become healthy, runs `/app/migrate`, exits successfully, and records successful migrations in PostgreSQL. The `backend` service starts only after the migration one-shot completes successfully.

PostgreSQL and uploaded attachments are stored in named Docker volumes.

## Stop

Stop containers without deleting volumes:

```powershell
docker compose down
```

Stop containers and remove application volumes for a clean database reset:

```powershell
docker compose down -v
```

Removing volumes deletes PostgreSQL data and uploaded attachment metadata/files.

## Configuration

The Compose defaults are suitable only for local development and assessment. Override them with an untracked environment file or shell variables:

| Variable | Default | Purpose |
|---|---|---|
| `POSTGRES_DB` | `projectsphere` | PostgreSQL database |
| `POSTGRES_USER` | `projectsphere` | PostgreSQL user |
| `POSTGRES_PASSWORD` | local development default | PostgreSQL password |
| `POSTGRES_PORT` | `5432` | Host PostgreSQL port |
| `FRONTEND_PORT` | `80` | Host frontend port |
| `JWT_SECRET` | local development default | JWT signing secret |
| `JWT_ISSUER` | `projectsphere` | JWT issuer |
| `JWT_TTL` | `15m` | JWT lifetime |
| `ATTACHMENT_MAX_BYTES` | `10485760` | Maximum upload size |
| `ATTACHMENT_ALLOWED_CONTENT_TYPES` | comma-separated media types | Upload allowlist |

Use a strong unique `POSTGRES_PASSWORD` and `JWT_SECRET` outside local development.
