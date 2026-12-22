# ProjectSphere ER diagram

```mermaid
erDiagram
    TENANT ||--o{ MEMBERSHIP : has
    USER ||--o{ MEMBERSHIP : has
    TENANT ||--o{ ROLE : defines
    ROLE ||--o{ MEMBERSHIP : assigns

    TENANT ||--o{ PROJECT : owns
    PROJECT ||--o{ PROJECT_MEMBER : contains
    MEMBERSHIP ||--o{ PROJECT_MEMBER : participates

    TENANT ||--o{ TASK : owns
    PROJECT ||--o{ TASK : contains
    MEMBERSHIP o|--o{ TASK : assigned
    MEMBERSHIP o|--o{ TASK : created

    TASK ||--o{ COMMENT : has
    MEMBERSHIP ||--o{ COMMENT : authors
    TASK ||--o{ ATTACHMENT : has
    MEMBERSHIP ||--o{ ATTACHMENT : uploads

    TENANT ||--o{ NOTIFICATION : owns
    MEMBERSHIP ||--o{ NOTIFICATION : receives
    TENANT ||--o{ AUDIT_LOG : owns
    MEMBERSHIP o|--o{ AUDIT_LOG : acts

    TENANT {
        uuid id PK
        string slug UK
        string name
        enum status
        timestamptz created_at
        timestamptz updated_at
    }
    USER {
        uuid id PK
        string name
        string email UK
        string password_hash
        enum platform_role
        boolean is_active
    }
    MEMBERSHIP {
        uuid id PK
        uuid tenant_id FK
        uuid user_id FK
        uuid role_id FK
        enum status
    }
    ROLE {
        uuid id PK
        uuid tenant_id FK
        string code
    }
    PROJECT {
        uuid id PK
        uuid tenant_id FK
        string name
        enum status
    }
    PROJECT_MEMBER {
        uuid id PK
        uuid tenant_id FK
        uuid project_id FK
        uuid membership_id FK
    }
    TASK {
        uuid id PK
        uuid tenant_id FK
        uuid project_id FK
        uuid assigned_membership_id FK
        string title
        enum status
        enum priority
    }
    COMMENT {
        uuid id PK
        uuid tenant_id FK
        uuid task_id FK
        uuid author_membership_id FK
        string content
    }
    ATTACHMENT {
        uuid id PK
        uuid tenant_id FK
        uuid task_id FK
        uuid uploaded_by_membership_id FK
        string storage_path
    }
    NOTIFICATION {
        uuid id PK
        uuid tenant_id FK
        uuid recipient_membership_id FK
        enum event_type
        boolean is_read
    }
    AUDIT_LOG {
        uuid id PK
        uuid tenant_id FK
        uuid actor_membership_id FK
        uuid actor_user_id FK
        string action
        enum entity_type
        uuid entity_id
    }
```

Ent source schemas are under `backend/ent/schema`. Composite SQL constraints in [001_tenant_integrity.sql](../backend/migrations/001_tenant_integrity.sql)
prevent tenant-owned relationships crossing tenant boundaries where feasible.
