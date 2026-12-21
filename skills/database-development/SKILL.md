# Skill: Database and Ent Development

## Purpose
Design and evolve ProjectSphere's PostgreSQL schema using Ent while preserving tenant isolation and data integrity.

## Before schema changes
1. Read root `AGENTS.md`.
2. Inspect existing Ent schemas and migration workflow.
3. Identify whether each entity is platform-wide or tenant-owned.
4. Identify uniqueness, relationship, deletion, and indexing requirements.
5. Consider existing data and migration compatibility.

## Tenant data modelling
- Tenant-owned records must have an explicit tenant relationship or tenant key.
- Make tenant scope part of repository query patterns.
- Use tenant-scoped uniqueness where appropriate, such as `(tenant_id, normalized_email)` if the business rule is per tenant.
- Do not rely only on globally unique IDs to provide tenant isolation.
- Ensure relationships cannot connect records across tenants unless explicitly allowed.
- Platform-level entities should be clearly distinguished from tenant-owned entities.

## Ent workflow
1. Add or update the schema in the project's Ent schema directory.
2. Define fields, types, defaults, validators, edges, indexes, and annotations as needed.
3. Generate Ent code using the repository's established command.
4. Review generated changes; do not hand-edit generated files.
5. Create/apply migrations using the project's migration strategy.
6. Test constraints, relationships, and tenant-scoped queries.
7. Update ER diagram and documentation.

## Data integrity
Use database constraints for invariants that must hold even if application code has a bug.
Add indexes for common filters and joins, especially tenant-scoped queries.
Use foreign keys and appropriate delete behavior.
Avoid storing derived values unless there is a clear consistency strategy.
Use transactions for related writes.

## Verification
Test:
- Duplicate values within a tenant.
- Same values across different tenants where allowed.
- Cross-tenant relationship attempts.
- Missing or invalid foreign keys.
- Delete/update behavior.
- Pagination and common filters at realistic data sizes.

## Completion checklist
- Schema reflects platform-wide versus tenant-owned data.
- Constraints and indexes are appropriate.
- Generated code and migrations are included.
- Cross-tenant access tests pass.
- ER diagram is updated.
