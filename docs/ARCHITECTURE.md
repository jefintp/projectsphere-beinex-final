# ProjectSphere system architecture

```mermaid
flowchart LR
    U[Browser] --> F[Angular/Nginx]
    F -->|/api/*| B[Go/Gin API]
    F -->|SPA routes| F
    B --> P[(PostgreSQL)]
    B --> A[Local attachment storage]
    B -->|JWT/RBAC/tenant checks| B

    subgraph Docker Compose
      F
      B
      P
      M[One-shot migrate]
      M --> P
    end
```

## Backend layers

`routes -> middleware/handlers -> services -> repositories -> Ent/PostgreSQL`

- Routes compose authentication and role/resource middleware.
- Handlers handle HTTP parsing and response mapping.
- Services implement role/business rules.
- Repositories scope tenant-owned persistence.
- Ent schemas and PostgreSQL constraints enforce/reinforce data integrity.

## Security boundaries

The browser supplies credentials and resource IDs, but never tenant or role authority. The JWT/session resolution derives
the authenticated user, role, and tenant from server-side identity data. Route guards are navigation aids; backend checks
remain authoritative.

Super Admin platform management is separated from tenant business routes. Exceptional tenant support access is not
implemented as a hidden bypass.

## Deployment

Docker Compose runs PostgreSQL, migration, backend, and Nginx frontend services. PostgreSQL and attachment storage use
named volumes.
