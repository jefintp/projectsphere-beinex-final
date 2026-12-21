# Skill: Docker, CI/CD, and Delivery

## Purpose
Package and validate ProjectSphere for repeatable local startup and assessment submission without allowing infrastructure work to block core functionality.

## Timing
Do not start by debugging Docker. First make the application run locally with documented environment variables and database migrations. Add Docker and CI after the core vertical slices work.

## Preparation from the beginning
- Keep secrets in environment variables or an untracked `.env`.
- Commit `.env.example` with placeholder values only.
- Keep dependency manifests and lockfiles current.
- Make database migration commands repeatable.
- Provide health endpoints and predictable startup configuration.
- Commit and push working increments regularly.

## Docker workflow
1. Add backend Dockerfile.
2. Add frontend Dockerfile using the appropriate build/runtime approach.
3. Add PostgreSQL and application services in Docker Compose.
4. Configure service-to-service hostnames and environment variables.
5. Add health checks and startup dependencies where practical.
6. Run migrations using a deliberate one-shot or startup strategy.
7. Verify the full stack from a clean environment.
8. Document ports, volumes, environment variables, and commands.

Do not bake secrets into images. Do not assume `localhost` is the database hostname from inside a container.

## CI workflow
Create a GitHub Actions or GitLab CI pipeline that:
1. Checks out the repository.
2. Sets up supported Go and Node versions.
3. Installs frontend dependencies reproducibly.
4. Runs frontend lint and tests.
5. Runs backend formatting checks and tests.
6. Builds the frontend and backend.
7. Optionally builds container images after tests pass.

A failing test or lint step should stop later build/publish steps.

## Delivery checklist
- Repository contains no secrets or local build artifacts.
- `.env.example` is complete but contains no real credentials.
- README includes local and Docker startup instructions.
- CI workflow is committed and its result is verified.
- Screenshots, test results, architecture/ER diagrams, API docs, and demo steps are prepared.
- State any incomplete items honestly.
