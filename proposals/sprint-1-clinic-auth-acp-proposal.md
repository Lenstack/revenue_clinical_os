# Sprint 1 — Clinic Domain + Auth Endpoints + Agent Control Plane

**SDD Change Proposal** | Sprint: 1 | Duration: 2 weeks | Status: Proposed

---

## 1. Intent

**What problem does this increment solve?**

Sprint 0 built the foundational platform (auth middleware, agent framework, CI/CD, Docker infrastructure). Sprint 1 makes the system usable by real tenants. Specifically:

- **No clinic can be created today** — there is no domain model, no SQL tables, no API endpoints for clinics, branches, chairs, users, or treatment catalogs.
- **No user can log in** — the JWE middleware exists but there are no `login`, `register`, `refresh`, or `logout` endpoints.
- **No agent configuration exists** — the AgentOrchestrator requires a `FeatureFlagService` to decide if a tenant can use an agent, but none exists.
- **No escalation workflow exists** — agents can set tasks to `WAITING_HUMAN` but there is no API to view or resolve those escalations.

**After Sprint 1:** A clinic can be registered (including wizard onboarding), configured with branches/chairs/users/schedules/treatments, its users can log in with full JWE auth (including 2FA TOTP), and the tenant's agent feature flags and escalation inbox are accessible via REST API.

---

## 2. Scope

### IN Scope (Sprint 1)

| ID | Deliverable | From Spec |
|----|-------------|-----------|
| S1-01 | **Clinic Domain** — DDD aggregates for Clinic (tenant root), Branch, Chair, User, WorkSchedule, TreatmentCatalog | §7, §15.2 |
| S1-02 | **Business Migrations** — `clinics`, `branches`, `chairs`, `users`, `work_schedules`, `schedule_exceptions`, `treatment_catalog`, `refresh_tokens` | §15.2, `dentalos_schema_v3.sql:100-273` |
| S1-03 | **Auth Endpoints** — `POST /api/v1/auth/login`, `POST /api/v1/auth/register`, `POST /api/v1/auth/refresh`, `POST /api/v1/auth/logout`, `POST /api/v1/auth/forgot-password`, `POST /api/v1/auth/2fa/setup`, `POST /api/v1/auth/2fa/verify` | §8 RF-CLINIC-001–004, §12 |
| S1-04 | **Use Cases: CreateClinic, OnboardClinic (wizard)** — 8-step wizard: legal data → main branch → hours → chairs → first dentist → services → WhatsApp → cancellation policy | §8 RF-CLINIC-001, PB-002 |
| S1-05 | **Use Cases: CreateUser, AssignRole, ManagePermissions** — User CRUD, role assignment (OWNER, ADMIN, DENTIST, ASSISTANT, RECEPTIONIST, ACCOUNTANT), permission resolution from PermissionMatrix | §8 RF-CLINIC-004, §12.2 |
| S1-06 | **HTTP Handlers** — REST CRUD for clinics, branches, chairs, users, work_schedules, treatment_catalog | §8 RF-CLINIC-002 |
| S1-07 | **Agent Control Plane** — `GET /api/v1/agents` (list agents per clinic), `GET /api/v1/agents/:name/tasks` (tasks per agent), `GET /api/v1/agents/:name/metrics` (realtime metrics) | §9 RF-ACP-001, RF-ACP-004 |
| S1-08 | **Agent Feature Flags** — `agent_feature_flags` table + API to enable/disable agents + config (limits, schedule, shadow mode). Implement `FeatureFlagService` interface from Sprint 0. | §15.8 (table), RF-ACP-003 |
| S1-09 | **Escalation Inbox API** — `GET /api/v1/escalations` (list pending), `GET /api/v1/escalations/:id` (detail), `POST /api/v1/escalations/:id/resolve` (approve/reject/modify) | §9 RF-ACP-002 |
| S1-10 | **Tests** — Domain ≥ 90%, Use cases ≥ 85% | §17.5 |

### Deferred from Sprint 0 (Carried into Sprint 1)

| ID | Deliverable | Originally Sprint 0? |
|----|-------------|---------------------|
| S1-D1 | **Watermill + Outbox Relay** — Wire `outbox_events` table to Watermill Redis Streams publisher. Implement `EventPublisher` interface. | S0-06 (partial) |
| S1-D2 | **Agent PostgreSQL Repositories** — Implement `agent_task_repo.go` and `agent_memory_repo.go` (interfaces exist in `agents/shared/domain/repository.go`). | S0-09 (partial) |
| S1-D3 | **Feature Flags Infrastructure** — Store in PostgreSQL (`agent_feature_flags`), cache in Redis. Implement wiring for `FeatureFlagService` into `AgentOrchestrator`. | S0-09 (partial) |

### OUT of Scope

| Item | Reason |
|------|--------|
| Patient domain & endpoints | Sprint 2 |
| Appointment domain & scheduling | Sprint 3 |
| Clinical records / HCE | Sprint 4 |
| Billing & invoices | Sprint 5 |
| Inventory | Sprint 6 |
| Marketing & campaigns | Sprint 7 |
| Analytics & reports | Sprint 8 |
| Portal del paciente | Sprint 9 |
| Stripe Billing & subscriptions | Sprint 10 |
| Individual agent implementations (SchedulerAgent, CollectorAgent, etc.) | Sprints 3–8 |
| Frontend / Web App / Mobile | Separate track |
| WhatsApp / SMS / Voice integrations | Sprints 3, 7 |
| MinIO / file storage | Sprint 4 |

---

## 3. Architecture Overview

### How Sprint 1 extends Sprint 0's foundation

```
┌────────────────────────────────────────────────────────────────────┐
│                    API GATEWAY (Fiber v3)                           │
│  Before: JWE middleware, RLS middleware, rate limiter, health      │
│  After:  + auth handlers (login/register/refresh/2FA)              │
│          + clinic CRUD handlers                                    │
│          + agent control plane handlers                            │
│          + escalation inbox handlers                               │
└────────┬──────────────────────────────────────────────────────────-┘
         │
┌────────▼──────┐   ┌──────────▼────────┐   ┌──────▼────────────────┐
│  CORE DOMAIN  │   │  AGENT RUNTIME     │   │  PLATFORM SERVICES    │
│  [NEW]        │   │  [EXTENDED]         │   │  [EXTENDED]           │
│               │   │                     │   │                        │
│  clinic/      │   │  + PostgreSQL repos │   │  auth/ + login flow   │
│   domain      │   │  + FeatureFlag svc  │   │  + 2FA TOTP           │
│   application │   │  + DB-backed flags  │   │  + password hashing   │
│   infra/pg    │   │                     │   │  + RTR endpoints      │
│   http        │   └────────┬──────────┘   │  + Watermill outbox    │
└────────┬──────┘            │               └────────────────────────┘
         │                   │
         │    ┌──────────────▼───────────────────────────────────────┐
         │    │              NEW: AGENT CONTROL PLANE                │
         │    │  Feature Flags CRUD · Escalation Inbox · Metrics     │
         │    └──────────────────────┬──────────────────────────────┘
         │                          │
┌────────▼──────────────────────────▼────────────────────────────────┐
│                EVENT BUS (Watermill + Redis Streams)                │
│   NEW: outbox relay polls outbox_events → publishes to Redis       │
│   New events: dental.platform.tenant.created                       │
└──────────────────────────────┬─────────────────────────────────────┘
                              │
┌──────────────────────────────▼─────────────────────────────────────┐
│                    PERSISTENCE LAYER                                 │
│   NEW tables: clinics, branches, chairs, users, refresh_tokens,     │
│   work_schedules, schedule_exceptions, treatment_catalog,           │
│   agent_feature_flags                                               │
└────────────────────────────────────────────────────────────────────┘
```

### Clean Architecture Structure for Sprint 1

```
server/internal/core/clinic/           ← NEW bounded context
├── domain/                            ← Zero external imports
│   ├── clinic.go                      ← Aggregate root
│   ├── branch.go                      ← Entity
│   ├── chair.go                       ← Entity
│   ├── user.go                        ← Entity (includes password_hash handling)
│   ├── work_schedule.go               ← Entity
│   ├── treatment.go                   ← Entity
│   ├── role.go                        ← Value Object + PermissionMatrix
│   ├── events.go                      ← Domain events (ClinicCreated, UserCreated)
│   └── repository.go                  ← Port interfaces
├── application/
│   ├── commands/
│   │   ├── create_clinic.go
│   │   ├── onboard_clinic.go          ← 8-step wizard
│   │   ├── configure_branch.go
│   │   ├── create_user.go
│   │   ├── assign_role.go
│   │   └── manage_permissions.go
│   └── queries/
│       ├── get_clinic.go
│       ├── list_branches.go
│       └── list_users.go
├── infrastructure/
│   └── postgres/
│       ├── clinic_repo.go
│       ├── branch_repo.go
│       ├── user_repo.go
│       └── scheduler_repo.go
└── interfaces/
    └── http/
        ├── clinic_handler.go
        ├── branch_handler.go
        ├── user_handler.go
        ├── auth_handler.go
        ├── agent_cp_handler.go         ← Agent Control Plane
        └── escalation_handler.go       ← Escalation Inbox

server/internal/platform/               ← Extended
├── auth/
│   ├── ...
│   ├── login.go                       ← NEW: login use case
│   ├── register.go                    ← NEW: register use case
│   └── totp.go                        ← NEW: 2FA TOTP

server/internal/agents/shared/
├── infrastructure/
│   └── postgres/
│       ├── agent_task_repo.go         ← NEW
│       └── agent_feature_flag_repo.go ← NEW
└── interfaces/
    └── http/
        ├── control_plane.go           ← NEW
        └── escalation.go              ← NEW

server/internal/shared/
└── infrastructure/
    └── watermill/
        └── outbox_relay.go            ← NEW
```

---

## 4. Key Technical Decisions

### 4.1 Password Hashing — bcrypt (not argon2)

| Decision | Rationale |
|----------|-----------|
| **Use bcrypt** for `password_hash` in `users` table | Argon2 is stronger but Go's `x/crypto/bcrypt` is sufficient for MVP, has no CGO dependencies, and is simpler to implement. Password complexity rules happen at validation layer. |

Tradeoff: If regulatory audit requires argon2id, we can migrate — bcrypt hashes and argon2 hashes can coexist (the verifier tries the newest algorithm first).

### 4.2 Auth Endpoints — Stateless (no sessions table)

| Decision | Rationale |
|----------|-----------|
| **Stateless JWE + Refresh Token Rotation (RTR)** | The RTR infrastructure already exists in Sprint 0 (`rtr.go`). Login generates a TokenPair, stores the refresh token hash in `refresh_tokens` table, and rotates on every use. This avoids server-side session state. |

### 4.3 2FA TOTP — Immutable backup codes

| Decision | Rationale |
|----------|-----------|
| **TOTP (RFC 6238) + 8 immutable backup codes** | TOTP is standard, QR-encoded for any authenticator app. Backup codes are generated at setup time, hashed (SHA-256) and stored in `users.totp_backup_codes`. Each backup code is single-use. |

### 4.4 Clinic slug as URL-safe identifier

| Decision | Rationale |
|----------|-----------|
| **`slug` column auto-generated from clinic name** | Used in URLs and as a human-readable identifier. Generation logic: `strconv.Slugify(name)` + uniqueness suffix if collision. Also serves as the subdomain for white-label. |

### 4.5 WorkSchedule as separate table (not JSONB)

| Decision | Rationale |
|----------|-----------|
| **Normalized `work_schedules` table** with per-day-of-week rows | Enables SQL queries like "find dentists available on Tuesday at 10:00" without parsing JSONB. Indexed by `(user_id, day_of_week)`. Slot conflicts can be checked via `EXCLUDE` or application logic. |

Tradeoff: More rows per user (7 if full week) vs. one JSONB row. The queryability wins for appointment scheduling in Sprint 3.

### 4.6 Agent Feature Flags — PostgreSQL + Redis cache

| Decision | Rationale |
|----------|-----------|
| **Primary in PostgreSQL `agent_feature_flags`, cache in Redis** with TTL 60s | Avoids DB hit on every EnqueueTask call (which happens at high frequency). Write-through: on update, invalidate Redis cache key `clinic:{id}:agent:{name}:flag`. Implements the `FeatureFlagService` interface from Sprint 0. |

### 4.7 Escalation Inbox — Query-driven (no dedicated table)

| Decision | Rationale |
|----------|-----------|
| **Escalation Inbox is a query over `agent_tasks`** where `status = 'WAITING_HUMAN'` | The escalation data is already embedded in `agent_tasks.escalation_info` (JSONB). No need for a separate table. The API returns a denormalized view with task context, patient info (read from patients table via JOIN), and action history. |

### 4.8 Watermill Outbox — Polling at 500ms interval

| Decision | Rationale |
|----------|-----------|
| **Poll-based outbox relay** (not PostgreSQL LISTEN/NOTIFY) | Simpler to implement, debug, and test. The `outbox_events` table already has an `idx_outbox_pending` index. Uses `SELECT ... FOR UPDATE SKIP LOCKED` for concurrent safety. Publishes via Watermill's Redis Streams Publisher. |

### 4.9 Fx Module Organization

| Decision | Rationale |
|----------|-----------|
| **One Fx module per bounded context** (`clinicfx`, `agentcpfx`, `platformfx`) | Follows the pattern from Sprint 0. Each module provides its domain, application, infrastructure, and HTTP handler dependencies. Composition Root in `cmd/api/main.go` imports them. |

---

## 5. Risks

| # | Risk | Likelihood | Impact | Mitigation |
|---|------|-----------|--------|------------|
| 1 | **Review budget exceeded** — Sprint 1 touches many packages (domain, application, infrastructure, handlers, migrations, auth) and includes 3 deferred items from Sprint 0. Estimated ~3,500–4,500 lines. | High | Medium | **Delivery strategy:** Split into 4 chained PRs (see §6). Each PR ≤ 1,200 lines. Use `ask-on-risk` for PRs crossing domain boundaries. |
| 2 | **Auth security gaps** — Login, 2FA, password reset, and RTR involve multiple attack surfaces (timing attacks, token leakage, CSRF, replay). | Medium | Critical | Dedicated auth security review as PR #2 gate. Every endpoint gets rate-limiting (5/min for login, 3/h for password reset). Mandatory test suite for auth with known attack patterns. |
| 3 | **FeatureFlags integration with Orchestrator** — The `AgentOrchestrator.EnqueueTask` already calls `featureFlag.IsEnabled()`. If the interface implementation is wrong, the entire agent pipeline breaks silently. | Medium | High | Integration test for `AgentOrchestrator` with real `FeatureFlagRepository` + Redis cache. Contract test verifying the interface contract matches Sprint 0's expectations. |

---

## 6. Delivery Strategy

### PR Structure (4 chained PRs, no stacked — sequential merge)

| PR # | Title | Components | Estimated Lines | Review Load |
|------|-------|-----------|----------------|-------------|
| **PR 1** | **Domain models + Migrations** | Clinic, Branch, Chair, User, WorkSchedule, TreatmentCatalog aggregates, domain events, repository interfaces, migration SQL files, domain unit tests | ~1,000 | Low (domain-only, zero infra) |
| **PR 2** | **Auth endpoints + Password/2FA** | Login, Register, Refresh, Logout, ForgotPassword handlers + bcrypt + TOTP setup/verify + RTR wiring + `refresh_tokens` migration + auth integration tests + rate limit config | ~1,200 | High (security-sensitive, needs careful review) |
| **PR 3** | **Use cases + HTTP CRUD + Watermill Outbox** | CreateClinic, OnboardClinic (wizard), ConfigureBranch, CreateUser, AssignRole, + HTTP handlers, PostgreSQL repositories, Watermill outbox relay, use case tests | ~1,200 | Medium (many files, each shallow) |
| **PR 4** | **Agent Control Plane + Feature Flags + Escalation Inbox + Agent PG repos** | AgentFeatureFlag repository + Redis cache, agent_task_repo.go, agent_memory_repo.go, AgentCP HTTP handlers, Escalation Inbox API, integration tests | ~1,000 | Medium (agent domain already tested in Sprint 0) |

**Total estimated:** ~4,400 lines across 4 PRs.

**Merge order:** PR 1 → PR 2 → PR 3 → PR 4. Sequential because PR 3 depends on PR 1's domain models, PR 4 depends on PR 3's handler patterns.

### CI Gate

All PRs must pass:
- `make test-unit` — all domain + use case tests
- Coverage gate: domain ≥ 90%, application ≥ 85%
- `make lint` — golangci-lint
- `make build` — compiles successfully

PR 2 (auth) additionally requires:
- Security scan with `gosec`
- Auth-specific integration tests (login attempts, token rotation, 2FA)
- No hardcoded secrets or credentials

---

## 7. Dependencies

### What must exist from Sprint 0 (all verified as done)

| Dependency | Sprint 0 Artifact | Status |
|-----------|-------------------|--------|
| Go module layout (cmd/api, internal/) | Done | ✅ |
| Fiber v3 + middleware (CORS, logger, recover, request_id) | Done | ✅ |
| JWE service (sign → encrypt, decrypt → verify) | `server/internal/platform/auth/service.go` | ✅ |
| JWTClaims struct + Valid() + HasPermission() | `server/internal/platform/auth/claims.go` | ✅ |
| JWEMiddleware (extract token, set locals) | `server/internal/platform/auth/middleware.go` | ✅ |
| Refresh Token Rotation (RTR) | `server/internal/platform/auth/rtr.go` | ✅ |
| Rate limiter (sliding window, Redis) | `server/internal/platform/auth/ratelimit.go` | ✅ |
| RLS middleware (SetRLSContext) | `server/internal/platform/auth/rls.go` | ✅ |
| Agent domain (AgentTask, Tool, EscalationInfo, Memory, Events) | `server/internal/agents/shared/domain/` | ✅ |
| AgentOrchestrator + AgentExecutor + Supervisor | `server/internal/agents/shared/application/` | ✅ |
| Config (Viper multi-env) | `server/internal/platform/config/` | ✅ |
| Logger (Zap) | `server/internal/platform/observability/` | ✅ |
| Docker Compose (10 services) | `server/docker/` + root `docker-compose.yml` | ✅ |
| CI/CD (GitHub Actions, coverage gate) | `.github/workflows/` | ✅ |
| Base migrations (extensions, ENUMs, agent_tables, outbox, RLS) | `server/migrations/000001-000004` | ✅ |
| Fx DI pattern (cmd/api/main.go) | Done | ✅ |

### What Sprint 1 introduces that Sprint 3+ depends on

| Sprint 1 Artifact | Needed By | Reason |
|-------------------|-----------|--------|
| `clinics` table + Clinic aggregate | Sprint 2 (Patient), Sprint 3 (Appointment) | All tables FK to clinics |
| `users` table + User aggregate | Sprint 3 (Appointment.dentist_id) | FK reference |
| `treatment_catalog` table | Sprint 3 (Appointment.treatment_ids) | FK reference, duration calculation |
| `work_schedules` table | Sprint 3 (GetAvailableSlots) | Source of truth for availability |
| `chairs` table | Sprint 3 (Appointment.chair_id) | FK reference |
| Auth endpoints + 2FA | All subsequent sprints | All API consumers |
| Agent Feature Flags | Sprints 3-8 (individual agents) | Each agent checks its flag |
| Escalation Inbox API | Sprints 3-8 (all agents) | All agents can escalate |
| Watermill outbox relay | Sprint 3+ | Domain events need EDA |

---

## 8. Acceptance Criteria

### Functional

- [ ] **AC-01:** A new clinic can be registered and go through the 8-step onboarding wizard, ending with `onboarding_completed = TRUE`
- [ ] **AC-02:** Each clinic can have multiple branches, each branch has chairs, and each chair has configurable specialties and equipment
- [ ] **AC-03:** Users can be created with any role from the PermissionMatrix; permissions are resolved correctly for each API call
- [ ] **AC-04:** Work schedules can be configured per user, per day of week, with break times and slot durations
- [ ] **AC-05:** Treatment catalog entries can be created with price, duration, category, and consumables
- [ ] **AC-06:** Login returns a JWE access token + refresh token; refresh rotates the token and invalidates the old one
- [ ] **AC-07:** 2FA TOTP can be enabled (QR code) and verified; backup codes can be used once each
- [ ] **AC-08:** Password reset generates a token, sends it (placeholder), and allows password change
- [ ] **AC-09:** Agent feature flags can be toggled per clinic per agent; config (limits, schedule, shadow mode) is persisted
- [ ] **AC-10:** Escalation inbox lists all tasks in `WAITING_HUMAN` status with context; actions (resolve/approve/reject) update the task
- [ ] **AC-11:** Watermill outbox relay polls every 500ms and publishes pending events to Redis Streams

### Non-Functional

- [ ] **AC-12:** Login requests > 5/min from same IP are rate-limited (HTTP 429)
- [ ] **AC-13:** All clinic data is isolated by RLS (each query has `app.clinic_id` set)
- [ ] **AC-14:** Domain layer coverage ≥ 90%, Use case coverage ≥ 85%
- [ ] **AC-15:** All new endpoints return standardized `SuccessResponse`/`ErrorResponse` envelope
- [ ] **AC-16:** All new tables have `created_at`, `updated_at`, and triggers for auto-update
- [ ] **AC-17:** All new tables have RLS policies enabled and active

---

## 9. Estimated Effort

| Phase | Days | Notes |
|-------|------|-------|
| Domain modeling + tests (PR 1) | 2.5 | Clinic, Branch, Chair, User, WorkSchedule, TreatmentCatalog — 6 aggregates, all TDD |
| Migrations (PR 1) | 0.5 | SQL + RLS policies + triggers |
| Auth endpoints + 2FA (PR 2) | 3 | Login/register/refresh/logout/forgot + TOTP setup & verify + bcrypt + security review |
| Use Cases + Repos (PR 3) | 3 | CreateClinic, OnboardClinic, ConfigureBranch, CreateUser, AssignRole + PG repos |
| HTTP Handlers (PR 3) | 1.5 | CRUD for all clinic entities |
| Watermill outbox relay (PR 3) | 1 | Outbox relay implementation + tests |
| Agent Control Plane (PR 4) | 1 | Feature flags CRUD, agent status/metrics endpoints |
| Escalation Inbox (PR 4) | 0.5 | Query + resolve endpoints |
| Agent PG repos (PR 4) | 1 | agent_task_repo + agent_memory_repo + tests |
| Feature flags infra (PR 4) | 0.5 | DB store + Redis cache + orchestration wiring |
| Cross-cutting: Fx modules, route registration, testing infra | 1 | Wiring everything into `cmd/api/main.go`, test helpers |
| Buffer / review cycles | 2 | Code review, security review, CI fixes |
| **Total** | **17 days** | ~3.5 calendar weeks at 5-day work weeks |

### Effort Notes

- Sprint 1 is **denser than Sprint 0** because it delivers business logic (domain, use cases, handlers) and platform infrastructure (auth, outbox, agent infra) simultaneously. The 3 deferred items from Sprint 0 add ~3 days.
- **Recommendation:** Actual working time is ~15 days; 2 days of buffer accounts for review cycles and CI fixes. If the team works 5 days/week, this fits in 3.5 calendar weeks (slightly over the 2-week sprint cadence). Options:
  - **Option A (recommended):** Accept 3-week sprint for Sprint 1, then revert to 2-week sprints from S2 onward.
  - **Option B:** Defer Watermill outbox relay (S1-D1) and Agent PG repos (S1-D2) to Sprint 2 to fit in 2 weeks. This would delay EDA capabilities.
  - **Option C:** Split into 2 sub-sprints: Sprint 1a (Domain + Auth + Migrations — weeks 1-2) and Sprint 1b (Use cases + CRUD + Agent CP + deferred items — weeks 3-4).

---

## 10. Key Interfaces to Respect from Sprint 0

These interfaces already exist and must be implemented by Sprint 1 code:

```go
// From agents/shared/domain/repository.go
type AgentTaskRepository interface {
    Save(ctx, task) error
    FindByID(ctx, id) (*AgentTask, error)
    FindPending(ctx, agentName, limit) ([]*AgentTask, error)
    UpdateStatus(ctx, id, status, output) error
}

type AgentMemoryRepository interface {
    Find(ctx, agentName, clinicID, subjectID, subjectType) (*AgentMemory, error)
    Save(ctx, memory) error
    SearchSimilar(ctx, agentName, clinicID, embedding, limit) ([]MemoryEntry, error)
}

type FeatureFlagService interface {
    IsEnabled(ctx, clinicID, agentName) (bool, error)
}

type EventPublisher interface {
    Publish(ctx, topic, payload) error
}
```

These are consumed by `AgentOrchestrator` which is already built and tested. Sprint 1's implementations must pass the same contracts.

---

<!-- Engram: capture_prompt=false (SDD artifact) -->
