# Engineering rules

## Source of truth

1. Challenge requirements
2. Approved feature specifications
3. Accepted ADRs
4. OpenAPI and AsyncAPI contracts
5. Tests
6. Code

## Before changing code

- Identify the owning bounded context and related specification.
- List affected invariants and contracts.
- Add or update tests before production code for domain behavior.
- Keep the change within one coherent responsibility.

## Code

- Use English for code and Portuguese for product documentation.
- Prefer explicit names and small cohesive units.
- Do not add comments that repeat the code.
- Do not add generated-by, co-author, assistant, or AI signatures.
- Do not introduce a dependency without a concrete use case.
- Domain packages must not import transport, persistence, messaging, or telemetry packages.
- A service must never access another service's database.
- Do not create generic `utils`, `helpers`, or `common` packages.

## Tests

- Domain invariants require unit tests.
- Persistence and messaging require integration tests against real dependencies.
- Critical user journeys require end-to-end tests.
- Concurrency and idempotency require dedicated reproducible tests.
- A bug fix starts with a failing regression test.

## Documentation

- Architectural decisions belong in ADRs.
- Runtime flows and boundaries use Mermaid diagrams.
- Contract changes update OpenAPI or AsyncAPI in the same change.
- Keep documentation factual and concise.

## Product constraints

- Follow `docs/design-system/README.md` for every interface change.
- Preserve the Korp color ratio, geometry, accessibility, responsive behavior, and functional motion.
- Follow `docs/product/fiscal-scope.md` for fiscal terminology and boundaries.
- Never present a local document as an authorized NF-e or NFS-e.
- Validate real Brazilian fiscal rules against current official documentation before implementation.
- AI and MCP changes must follow `docs/adr/ADR-004-ai-and-mcp-boundaries.md`.
- Never grant AI or MCP tools direct database access or bypass application use cases.
- MCP write tools require user approval, RBAC, idempotency, and audit records.

## Git

- Use Conventional Commits with short subjects.
- Reference the specification in the commit body when applicable.
- Do not add AI signatures or verbose generated descriptions.
- Feature branches follow `feature/{SPEC-ID}-{slug}`.
