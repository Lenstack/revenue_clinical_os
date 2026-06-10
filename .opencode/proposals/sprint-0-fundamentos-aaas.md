# SDD Change Proposal — Sprint 0: Fundamentos AaaS

> **Proposal ID**: `sprint-0-fundamentos-aaas`
> **Status**: DRAFT · Awaiting Approval
> **Author**: SDD Propose Agent
> **Created**: 2026-06-09

---

## 1. Intent

**Qué problema resuelve este incremento:** El repositorio es greenfield — solo existen los specs y el schema. No hay código ejecutable, no hay entorno de desarrollo, no hay pipeline. Sin este sprint, ningún equipo puede arrancar desarrollo de negocio (clínicas, pacientes, citas, agentes).

**Lo que entrega:** Un proyecto Go **compilable y testeable** con el esqueleto completo de la aplicación, el framework de agentes (AaaS) funcionando con tests, el entorno Docker listo para desarrollo local, y CI/CD verde con cobertura obligatoria. Es la **base sobre la que se construye todo lo demás**.

---

## 2. Scope

### ✅ IN — Lo que Entrega Este Sprint

| Área | Componentes |
|------|-------------|
| **Project Structure** | `server/` con Clean Architecture: `cmd/` (4 entrypoints), `internal/` (shared/ · core/ · agents/ · platform/), `migrations/`, `config/`, `docker/`, Makefile |
| **Docker Environment** | `docker-compose.yml` + `docker-compose.dev.yml` con: PostgreSQL 16 + pgvector, Redis 7, API service (hot-reload), MinIO, Traefik, Jaeger, Prometheus, Grafana |
| **Go App Skeleton** | Fiber v3 HTTP server gestionado por Uber Fx (`fx.Lifecycle`), Viper multi-env (dev/staging/prod), Zap logger estructurado, middleware estándar (recover, requestid, cors, logger) |
| **Agent Framework Core** | Domain interfaces (`AgentService`, `AgentTask`, `Tool`, `AgentMemory`, `EscalationInfo`), `AgentOrchestrator` con validación y enqueue, `AgentExecutor` con ciclo ReAct (`Perceive→Plan→Execute→Reflect`), `ToolRegistry` con JSON Schema, `MockLLMClient` determinístico, políticas de retry y circuit breaker |
| **Database Foundation** | Migrations base (golang-migrate) con: extensiones (uuid-ossp, pgcrypto, pg_trgm, unaccent, vector), ENUMs completos (clinic_plan, appointment_status, agent_task_status, etc.), utility functions (`fn_set_updated_at`, `fn_create_clinic_rls_policy`), estructura de tablas del módulo de agentes (`agent_tasks`, `agent_memory`), outbox_events, RLS infrastructure (ENABLE + policies base) |
| **Auth Foundation** | JWE middleware (go-jose/v2), refresh token rotation, rate limiting con Redis sliding window, API envelope estándar (`SuccessResponse`/`ErrorResponse`) |
| **CI/CD** | GitHub Actions: `test` (unit + integration), `lint` (golangci-lint), `build` (todos los cmd/), coverage gate 80%, Docker build + push |
| **Makefile** | Targets: `dev`, `build`, `test`, `test-unit`, `test-integration`, `lint`, `migrate-up`, `migrate-down`, `generate`, `coverage-gate` |

### ❌ OUT — Lo que NO Entrega Este Sprint

| Aspecto | Motivo | Sprint Destino |
|---------|--------|----------------|
| Watermill event bus (pub/sub runtime) | Requiere más infraestructura de mensajería; la tabla outbox está creada pero no hay relay | Sprint 1 |
| SQLC generated queries | Depende de tener tablas de negocio definidas | Sprint 1+ |
| PostgreSQL DB roles (`dentalos_app`, `dentalos_analytics`, etc.) | Requiere superuser; se hará en script init separado | Sprint 1 |
| Business logic (clínicas, pacientes, citas, facturación) | Es el core domain de sprints 1–6 | Sprint 1 |
| Agentes de negocio (SchedulerAgent, CollectorAgent, etc.) | Dependen de sus bounded contexts | Sprint 3+ |
| Frontend (React) | No hay cliente aún | Sprint 9 |
| pg_cron extension | No crítica para fundaciones; se añade cuando haya jobs DB | Sprint 3 |
| HashiCorp Vault | Para producción; dev usa env vars | Sprint 10 |
| Read-replica para AnalyticsAgent | Infraestructura separada | Sprint 8 |

---

## 3. Architecture Overview

### 3.1 Directorio Raíz

```
revenue_clinical_os/
├── server/              ← Todo el backend Go (Clean Architecture + DDD + AaaS)
│   ├── cmd/             ← 4 entrypoints binarios
│   ├── internal/        ← Código privado (shared, core, agents, platform)
│   ├── migrations/      ← Migraciones versionadas (golang-migrate)
│   ├── config/          ← Viper config + YAML por entorno
│   ├── docker/          ← Dockerfiles multi-stage
│   ├── Makefile
│   └── go.mod
├── client/              ← Frontend React (futuro)
├── docker-compose.yml   ← Servicios para desarrollo
├── docker-compose.dev.yml
└── .github/workflows/   ← CI/CD
```

### 3.2 Estructura Interna (server/)

```
server/
├── cmd/
│   ├── api/             ── HTTP API Gateway (Fiber v3) — Composition Root
│   │   └── main.go       Punto de entrada con Uber Fx
│   ├── agent-runner/    ── Proceso dedicado a ejecutar AgentTasks del queue
│   ├── worker/          ── Consumidores de eventos Watermill (futuro)
│   └── scheduler/       ── Cron jobs
│
├── internal/
│   ├── shared/domain/   ── Shared Kernel: UUID wrappers tipados, Money VO,
│   │                        pagination, domain_event.go, testhelpers
│   │
│   ├── agents/shared/   ── AaaS Framework
│   │   ├── domain/        AgentService interface, AgentTask aggregate,
│   │   │                   Tool, AgentMemory, EscalationInfo, events
│   │   ├── application/   AgentOrchestrator, AgentExecutor (ReAct),
│   │   │                   AgentSupervisor (circuit breaker), AgentRegistry
│   │   ├── infrastructure/ (postgres repos, LLM client interface)
│   │   └── testhelpers/   MockLLMClient, MockTool, AgentTaskBuilder
│   │
│   ├── platform/        ── Cross-cutting services
│   │   ├── auth/          JWE middleware, refresh token, rate limiter
│   │   └── observability/ Tracing, metrics, logging setup
│   │
│   └── core/            ── Bounded contexts (sprints 1+)
│       ├── clinic/
│       ├── patient/
│       ├── appointment/
│       ├── clinical/
│       ├── billing/
│       ├── inventory/
│       └── marketing/
│
├── migrations/          ── Archivos .up.sql / .down.sql
├── config/              ── config.go (Viper struct) + YAMLs
├── docker/              ── Dockerfiles multi-stage
├── Makefile
└── go.mod
```

### 3.3 Diagrama de Capas (Runtime)

```
┌─────────────────────────────────────────┐
│  cmd/api (Fiber v3 + Uber Fx)           │
│  ┌────────── ─ ─ ─ ─ ─ ─ ─ ─ ────┐    │
│  │ Middleware stack: recover →       │    │
│  │ requestid → cors → logger → jwe   │    │
│  │ → rls_context → rate_limiter      │    │
│  └─────────────────────────────────┘    │
├─────────────────────────────────────────┤
│  plugins/ (Uber Fx)                     │
│  ┌───────────┐ ┌──────────┐ ┌───────┐  │
│  │ Config    │ │ Logger   │ │ Agent  │  │
│  │ (Viper)   │ │ (Zap)    │ │Runtime │  │
│  └───────────┘ └──────────┘ └───────┘  │
├─────────────────────────────────────────┤
│  internal/                               │
│  ┌─────────────────────────────────────┐│
│  │ agents/shared/  AgentFramework Core  ││
│  │ Orchestrator · Executor · Registry   ││
│  │ ToolRegistry · MockLLMClient         ││
│  └─────────────────────────────────────┘│
└─────────────────────────────────────────┘
```

---

## 4. Key Technical Decisions

| # | Decisión | Alternativa Considerada | Rationale |
|---|----------|------------------------|-----------|
| 1 | **Uber Fx** como DI (vs. Wire del spec) | Wire (manual codegen) | Fx proporciona lifecycle (`fx.Lifecycle`), startup/shutdown graceful, integración nativa con contextos. Wire requiere codegen externo y no maneja ciclo de vida. Fx reduce boilerplate en los 4 entrypoints. |
| 2 | **Fiber v3** con middleware en cadena | Gin, Echo | Spec manda Fiber v3. Es el framework más rápido de Go, soporta middleware idiomático, y tiene buen soporte para contextos. |
| 3 | **go-jose/v2** para JWE | golang-jwt (solo JWS) | JWE cifra el payload del token (no solo firma). Crítico para PII en claims (clinic_id, user_id, role). El spec exige JWE. |
| 4 | **golang-migrate** (file-based) | goose, atlas | Spec lo define. Migraciones versionadas en SQL plano, sin dependencias de runtime. Compatible con CI/CD. |
| 5 | **MockLLMClient determinístico** | Mock generado por gomock | Los tests de agentes necesitan respuestas predecibles del LLM. Un mock determinístico permite TDD sin llamadas reales a OpenAI/Anthropic y sin gastar tokens. |
| 6 | **Viper multi-env** | envconfig, godotenv | Spec lo define. Soporta YAML + env override + watch. Ideal para los 3 entornos (dev/staging/prod). |
| 7 | **Redis sliding window para rate limiting** | Token bucket (en memoria) | Redis es compartido entre instancias, soporta ventanas deslizantes atómicas con `ZREMRANGEBYSCORE`. No hay race conditions al escalar horizontalmente. |
| 8 | **4 entrypoints separados** (api, agent-runner, worker, scheduler) | Monolito con gorutinas | Escalamiento independiente. El agent-runner puede tener más réplicas que el API. El scheduler no necesita exponer puertos HTTP. Especificación AaaS. |
| 9 | **pgvector + ivfflat** para embeddings | Sin vector, búsqueda solo textual | Sprint 0 deja la extensión instalada y el índice ivfflat creado. Los agentes usarán pgvector para long-term memory en sprints posteriores. |
| 10 | **ask-on-risk** como delivery strategy | auto-chain, single-pr | El sprint 0 es grande (~3000+ líneas) pero cohesivo. Con ask-on-risk revisamos si es seguro meter todo en un PR o si conviene encadenar. |

### 4.1 Nota sobre Uber Fx vs. Wire (Deviation del Spec)

El spec original usa **Wire** para DI. Se reemplaza por **Uber Fx** por las siguientes razones:

- **Lifecycle management**: `fx.Lifecycle` permite iniciar/detener servidores HTTP, conectarse a DB, etc. sin boilerplate de `signal.Notify`.
- **Menos codegen**: Wire necesita `wire generate` cada vez que cambia un provider. Fx es puramente runtime.
- **Graceful shutdown**: Fx maneja `SIGINT`/`SIGTERM` y propaga cancelación a todos los componentes.
- **Ecosystem**: Fx es el DI framework más adoptado en Go para sistemas grandes (Uber, otros).

**Impacto**: La estructura de `cmd/api/main.go` cambia de `wire.Build(...)` a `fx.New(...)`. Todos los providers (config, logger, db, repos, handlers) se registran con `fx.Provide`. Los entrypoints no tienen archivos `wire.go`.

---

## 5. Risks

| # | Riesgo | Probabilidad | Impacto | Mitigación |
|---|--------|-------------|---------|------------|
| 1 | **Scope creep**: querer incluir Watermill o SQLC en este sprint | Alta | Retraso de semanas | El scope está definido explícitamente en la sección 2. Cualquier adición requiere nueva propuesta |
| 2 | **Dependencias externas**: pgvector no disponible en Docker oficial PostgreSQL 16 | Baja | Bloqueante | Usar imagen `pgvector/pgvector:pg16` (mantenida por el equipo de pgvector). Verificada en POC |
| 3 | **Cobertura 80% desde el inicio**: los tests del Agent Framework requieren diseño cuidadoso de mocks | Media | CI rojo si no se alcanza | Los mocks (MockLLMClient, MockTool, AgentTaskBuilder) se diseñan primero (TDD). Coverage gate mide global, no por paquete — el boilerplate de infra puede diluir |

---

## 6. Delivery Strategy

**Estrategia:** `ask-on-risk`

Este sprint produce un cambio grande (~3500–5000 líneas) porque incluye scaffolding, Docker, CI/CD, Agent Framework, y base de datos. La naturaleza cohesiva del sprint hace difícil dividirlo sin que cada slice sea no-funcional.

**Propuesta de entrega:**

| Slice | Descripción | Líneas estimadas | Review Budget |
|-------|-------------|-----------------|---------------|
| **Slice A** | Project structure + Go module + Makefile + Docker Compose + CI/CD | ~800 | ✅ Dentro del budget |
| **Slice B** | Go skeleton (main.go, Fiber, Viper, Zap, middleware) + Auth Foundation (JWE, rate limiter, envelope) | ~1000 | ⚠️ Ligeramente sobre |
| **Slice C** | Database Foundation (migrations base, extensions, ENUMs, utility functions, RLS) | ~800 | ✅ Dentro del budget |
| **Slice D** | Agent Framework Core (domain interfaces, orchestrator, executor, tool registry, mock LLM, circuit breaker) + tests | ~1500 | ❌ Excede |
| **Slice E** | Agent Framework tests + coverage gate validation | ~500 | ✅ Dentro del budget |

**Decisión:** Presentar los slices A+B como un único PR (1800 líneas ≈ review factible con cognitive-doc-design), y C+D+E como segundo PR (2300 líneas). Preguntar al approver si acepta 2 PRs o prefiere 3.

**Regla:** Si cualquier slice individual excede 400 líneas después de aplicar work-unit-commits, se divide en commits independientes pero dentro del mismo PR.

---

## 7. Dependencies

| Dependencia | Tipo | Estado | Notas |
|-------------|------|--------|-------|
| Go 1.26.2 | Toolchain | ✅ Instalado | `go version` debe mostrar 1.26.2 |
| Docker + Docker Compose v2 | Infraestructura | ✅ Instalado | Para entorno dev |
| PostgreSQL 16 + pgvector | Infraestructura | 🔲 Imagen Docker | `pgvector/pgvector:pg16` |
| Redis 7 | Infraestructura | 🔲 Imagen Docker | `redis:7-alpine` |
| MinIO | Infraestructura | 🔲 Imagen Docker | Para storage de archivos |
| Traefik v3 | Infraestructura | 🔲 Imagen Docker | Reverse proxy local |
| Jaeger + Prometheus + Grafana | Observabilidad | 🔲 Imágenes Docker | dashboards base |
| GitHub Actions | CI/CD | ✅ Disponible | Repo en GitHub |
| HashiCorp Vault | Secrets | ❌ Diferido | No crítico para dev |
| Stripe / Wompi | PSP | ❌ Diferido | Sprint 5 |
| Twilio / SendGrid | Notificaciones | ❌ Diferido | Sprint 7 |

---

## 8. Acceptance Criteria

| # | Criterio | Verificación |
|---|----------|-------------|
| AC-01 | `make dev` levanta todos los servicios (PostgreSQL, Redis, API, MinIO, Traefik, Jaeger, Prometheus, Grafana) y el API responde HTTP 200 en `/health` | `curl -f http://localhost:3000/health` |
| AC-02 | `make test` pasa todos los tests (unit + integración) | CI verde |
| AC-03 | `make coverage-gate` reporta ≥ 80% de cobertura | CI no falla |
| AC-04 | `make lint` pasa sin errores | CI no falla |
| AC-05 | `make build` produce 4 binarios compilados (api, agent-runner, worker, scheduler) | `go build ./cmd/...` exitoso |
| AC-06 | `make migrate-up` ejecuta migraciones base y las extensiones están disponibles | `\dx` en PostgreSQL muestra uuid-ossp, pgcrypto, pg_trgm, unaccent, vector |
| AC-07 | AgentExecutor ejecuta ciclo ReAct completo con MockLLMClient y retorna resultado | Test unitario pasa |
| AC-08 | JWE middleware rechaza peticiones sin token y acepta token válido | Tests de integración |
| AC-09 | Rate limiter bloquea después de N requests en ventana de T segundos | Test unitario |
| AC-10 | API retorna `SuccessResponse`/`ErrorResponse` con formato estándar | Test de handler |
| AC-11 | Docker images se construyen correctamente en CI | GitHub Actions build job verde |
| AC-12 | ToolRegistry registra tools con JSON Schema y las resuelve por nombre | Test unitario pasa |

---

## 9. Estimated Effort

| Actividad | Estimación |
|-----------|-----------|
| Project structure + Go module init + Makefile | 0.5 días |
| Docker Compose + Dockerfiles | 1 día |
| Go skeleton (Fiber, Viper, Zap, middleware) | 1 día |
| Auth foundation (JWE, rate limiter, envelope) | 1.5 días |
| Database migrations base | 1 día |
| Agent Framework Core (domain + application) | 3 días |
| Agent Framework tests (MockLLM, ToolRegistry, Executor) | 1.5 días |
| CI/CD pipeline (GitHub Actions + golangci-lint) | 1 día |
| Integration testing + debugging | 1 día |
| **Total** | **~11.5 días hábiles** |
| **En sprints** | **1 sprint de 2 semanas** |

**Asunción:** 1 desarrollador senior con experiencia en Go, Fiber, PostgreSQL, y Docker.

---

## 10. Session Configuration

| Parámetro | Valor |
|-----------|-------|
| Artifact Store | Engram (memory-only, sin archivos) |
| Execution Mode | Automatic |
| Delivery Strategy | ask-on-risk |
| Review Budget | 800 líneas por PR |

---

## 11. Referencias

- [Spec técnica consolidada v3.0.0](file:///home/dev/Documentos/github/revenue_clinical_os/dentalos_spec_v3.md) — Documento maestro de especificación
- [Schema SQL v3.0.0](file:///home/dev/Documentos/github/revenue_clinical_os/dentalos_schema_v3.sql) — Schema de producción completo
- **Sprint 0 en el spec**: Sección 20, páginas 67–69 (IDs S0-01 a S0-15)
- **Agent Framework**: Sección 6 del spec (páginas 12–18)
- **Estructura de proyecto**: Sección 16 del spec (páginas 46–51)
- **Convenciones**: Sección 21 del spec (naming, reglas arquitecturales)
