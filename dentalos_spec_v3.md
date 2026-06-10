# ESPECIFICACIÓN TÉCNICA CONSOLIDADA — DentalOS
**Versión:** 3.0.0 — Definitiva  
**Clasificación:** Confidencial — Documento Técnico Interno  
**Stack:** Go · PostgreSQL 16 (RLS + pgvector) · Redis 7 · Watermill · Fiber v3 · Docker  
**Paradigma:** Agent-as-a-Service (AaaS) · Clean Architecture · DDD · EDA · TDD · SOLID  
**Fecha:** 2025

---

## TABLA DE CONTENIDOS

1. [Resumen Ejecutivo](#1-resumen-ejecutivo)
2. [Mapa de Problemas y Soluciones](#2-mapa-de-problemas-y-soluciones)
3. [KPIs de Negocio](#3-kpis-de-negocio)
4. [Arquitectura del Sistema](#4-arquitectura-del-sistema)
5. [Stack Tecnológico](#5-stack-tecnológico)
6. [Agent-as-a-Service — Framework Central](#6-agent-as-a-service--framework-central)
7. [Modelo de Dominio (DDD)](#7-modelo-de-dominio-ddd)
8. [Requerimientos Funcionales por Módulo](#8-requerimientos-funcionales-por-módulo)
9. [Diseño de los 6 Agentes de IA](#9-diseño-de-los-6-agentes-de-ia)
10. [Requerimientos No Funcionales](#10-requerimientos-no-funcionales)
11. [Arquitectura EDA con Watermill](#11-arquitectura-eda-con-watermill)
12. [Seguridad: JWE, Roles y Permisos](#12-seguridad-jwe-roles-y-permisos)
13. [Estándar de Respuesta de API](#13-estándar-de-respuesta-de-api)
14. [Infraestructura: Docker y Cron Jobs](#14-infraestructura-docker-y-cron-jobs)
15. [Esquema de Base de Datos](#15-esquema-de-base-de-datos)
16. [Estructura de Proyecto Go](#16-estructura-de-proyecto-go)
17. [Estrategia de Testing TDD](#17-estrategia-de-testing-tdd)
18. [Procesos de Negocio Detallados](#18-procesos-de-negocio-detallados)
19. [Actores del Sistema](#19-actores-del-sistema)
20. [Plan de Sprints](#20-plan-de-sprints)
21. [Convenciones y Reglas Arquitecturales](#21-convenciones-y-reglas-arquitecturales)

---

## 1. RESUMEN EJECUTIVO

**DentalOS** es una plataforma SaaS multi-tenant para clínicas odontológicas construida sobre el paradigma **Agent-as-a-Service (AaaS)**. Cada Agente de IA es un servicio autónomo de primera clase con dominio propio, ciclo de vida, estado persistente, herramientas y contratos de comunicación definidos.

El sistema no es solo software de gestión: es un **operador automático de clínica** que ejecuta las tareas repetitivas, costosas y propensas a error que hoy hace el personal, liberando al equipo humano para lo que no puede ser automatizado.

### Principio Rector

> **"El agente no reemplaza al profesional; elimina la fricción administrativa que le impide hacer su trabajo."**

### Impacto Cuantificado

| Indicador | Sin DentalOS | Con DentalOS |
|-----------|-------------|-------------|
| Costo operativo administrativo | 100% | −40 a −60% |
| Tasa de no-shows | 15–25% | < 5% |
| Días promedio de cartera vencida (DSO) | > 45 días | < 15 días |
| Tasa de ocupación de sillas | 60–70% | ≥ 85% |
| Tiempo de agendamiento | 8–12 min (llamada) | < 2 min (AI Agent) |
| Pacientes reactivados / año | < 10% | > 25% |
| Ticket promedio | base | +25% (sugerencias complementarias) |

---

## 2. MAPA DE PROBLEMAS Y SOLUCIONES

### 2.1 Diagnóstico de la Clínica Dental Sin Sistema

```
PROBLEMA CRÍTICO → CAUSA RAÍZ → COSTO REAL

No-shows (20%+ de citas)
  → Recordatorios manuales e inconsistentes
  → Silla vacía = ingreso cero + costo fijo intacto

Cartera vencida sin gestionar
  → Seguimiento manual post-cita no ocurre
  → Capital inmovilizado > 60 días promedio

Agenda sub-ocupada
  → Cancelaciones no reasignadas a lista de espera
  → Visibilidad nula de slots disponibles 24/7

Historia clínica en papel/Excel
  → Sin acceso rápido al historial
  → Sin alertas de alergias, sin trazabilidad

Inventario reactivo
  → Stockouts en materiales críticos detienen tratamientos
  → Compras de emergencia al doble del precio

Pacientes inactivos no reactivados
  → Sin seguimiento después de 90+ días
  → Pérdida silenciosa de pacientes a competencia

Diagnóstico sin apoyo IA
  → Solo el odontólogo presente puede evaluar
  → Sin segunda opinión rápida en radiografías
```

### 2.2 Solución por Dominio

| Dominio | Pain Específico | Solución DentalOS |
|---------|----------------|-------------------|
| Agendamiento | Manual, WhatsApp, llamadas | SchedulerAgent 24/7 + autoagendamiento online |
| Recordatorios | Staff llama a cada paciente | Secuencia multicapa automática (72h→24h→2h→voz) |
| Cobros | Seguimiento manual post-cita | CollectorAgent con campaña escalonada y negociación |
| Historia clínica | Papel o Excel desconectado | HCE digital con odontograma interactivo + firma digital |
| Diagnóstico | Solo con el odontólogo | DiagnosticAgent asiste en radiografías y planes |
| Inventario | Hojas de cálculo, stockouts | InventoryAgent con proyección + OC automáticas |
| Retención | Reactiva, sin seguimiento | MarketingAgent proactivo con scoring y campañas |
| Reportes | Manuales, tardíos, inexactos | AnalyticsAgent + dashboards en tiempo real |

---

## 3. KPIs DE NEGOCIO

### 3.1 Objetivos Primarios

- Reducir costos operativos ≥ 40% en personal administrativo mediante automatización
- Reducir no-shows de ~20% a < 5% con recordatorios inteligentes y penalizaciones
- Incrementar ticket promedio +25% mediante sugerencias de tratamientos complementarios
- Reducir cartera vencida > 30 días en 70%
- Maximizar tasa de ocupación de sillas ≥ 85%

### 3.2 KPIs por Módulo

```
AGENDAMIENTO
  tasa de autoagendamiento online .............. > 60%
  tiempo de confirmación de cita (AI Agent) ... < 2 min
  tasa de no-show ............................ < 5%
  lead-to-appointment conversion ............. > 35%

CLÍNICO
  tiempo ingreso odontograma/evolución ........ < 5 min
  adherencia a planes de tratamiento ......... > 80%
  tiempo diagnóstico → inicio tratamiento .... < 7 días

FACTURACIÓN Y COBROS
  días de cartera (DSO) ...................... < 15 días
  tasa de cobro primer intento ............... > 70%
  tiempo de facturación post-cita ............ < 5 min
  tasa de recuperación deuda vencida ......... > 60%

INVENTARIO
  stockout crítico ........................... 0 eventos/mes
  reducción de desperdicio ................... > 30%

MARKETING Y RETENCIÓN
  tasa de retorno paciente 12 meses .......... > 75%
  NPS promedio ............................... > 70
  tasa de reactivación inactivos ............. > 25%

AGENTES (métricas propias AaaS)
  tasa de escalación por agente .............. < 15%
  tasa de éxito de tarea por agente .......... > 85%
  tokens LLM consumidos por tarea ............ monitoreados
```

---

## 4. ARQUITECTURA DEL SISTEMA

### 4.1 Vista de Alto Nivel

```
┌─────────────────────────────────────────────────────────────────────┐
│                         CLIENT LAYER                                 │
│   Web App (React vite)  │  Mobile (React Native)  │  WhatsApp/SMS/Email│
└──────────────────────────────┬──────────────────────────────────────┘
                               │
┌──────────────────────────────▼──────────────────────────────────────┐
│                    API GATEWAY (Fiber v3)                             │
│  JWE Auth · RBAC · Rate Limiting · Request Validation · Correlation  │
└────────┬─────────────────────┬────────────────────┬─────────────────┘
         │                     │                    │
┌────────▼──────┐   ┌──────────▼────────┐   ┌──────▼────────────────┐
│  CORE DOMAIN  │   │  AGENT RUNTIME    │   │  PLATFORM SERVICES    │
│               │   │                   │   │                        │
│  clinic/      │   │  orchestrator     │   │  auth/                 │
│  patient/     │   │  registry         │   │  notifications/        │
│  appointment/ │   │  executor         │   │  storage/ (MinIO)      │
│  clinical/    │   │  supervisor       │   │  billing-psp/          │
│  billing/     │   │  (circuit breaker)│   │  observability/        │
│  inventory/   │   │                   │   │  featureflags/         │
│  marketing/   │   └────────┬──────────┘   └────────────────────────┘
└────────┬──────┘            │
         │         ┌─────────▼──────────────────────────────────────┐
         │         │           AGENT SERVICES LAYER                  │
         │         │  SchedulerAgent · CollectorAgent · Inventory    │
         │         │  DiagnosticAgent · MarketingAgent · Analytics   │
         │         └────────────────────┬───────────────────────────┘
         │                              │
┌────────▼──────────────────────────────▼────────────────────────────┐
│                EVENT BUS (Watermill + Redis Streams)                 │
│   dental.core.* │ dental.agent.* │ dental.platform.*               │
└──────────────────────────────┬─────────────────────────────────────┘
                               │
┌──────────────────────────────▼─────────────────────────────────────┐
│                    PERSISTENCE LAYER                                 │
│   PostgreSQL 16 (RLS multi-tenant + pgvector) │ Redis 7 │ MinIO    │
└────────────────────────────────────────────────────────────────────┘
```

### 4.2 Principio Agent-as-a-Service

Un agente cumple los siguientes contratos para ser considerado "ciudadano de primer nivel":

```
✦ Tiene Bounded Context propio con domain model completo
✦ Expone puertos de entrada: EventPort · SchedulePort · APIPort
✦ Expone puertos de salida: ToolPort · EventPublisherPort · NotificationPort
✦ Persiste su estado: AgentTask, AgentSession, AgentMemory
✦ Es observable: toda acción genera AgentActionEvent trazable
✦ Tiene SLA propio: timeout, retry policy, circuit breaker
✦ Puede pausarse/reanudarse/reemplazarse sin afectar el sistema core
✦ Escala independientemente
✦ Human-in-the-loop: protocolo de escalación formalizado en el dominio
```

### 4.3 Ciclo de Ejecución — Patrón ReAct Extendido

```
Trigger (Evento / Cron / HTTP)
         │
         ▼
    ┌─────────────────────────────────────────┐
    │  PERCEIVE: cargar AgentMemory relevante  │
    └──────────────────┬──────────────────────┘
                       ▼
    ┌─────────────────────────────────────────┐
    │  PLAN: LLM genera plan con tool calls    │
    └──────────────────┬──────────────────────┘
                       ▼
    ┌─────────────────────────────────────────┐
    │  EXECUTE: ejecutar tool calls en orden   │◄── Human-in-Loop si:
    └──────────────────┬──────────────────────┘    confidence < umbral
                       ▼                            amount > límite
    ┌─────────────────────────────────────────┐    retries agotados
    │  REFLECT: actualizar memoria, métricas   │
    └─────────────────────────────────────────┘
```

### 4.4 Multi-Tenancy

```
Aislamiento:
  PostgreSQL RLS:  política por clinic_id en TODAS las tablas
  JWT Claims:      { clinic_id, user_id, role, permissions[] }
  Redis:           "clinic:{id}:agent:{name}:session:{id}"
  Watermill:       "dental.{context}.{aggregate}.{event}"
  Storage:         /uploads/{clinic_id}/{year}/{month}/

Tiers de suscripción:
  FREE:       1 odontólogo · 100 pacientes/mes · sin Agents
  STARTER:    3 odontólogos · 500 pacientes/mes · solo SchedulerAgent
  PRO:        10 odontólogos · ilimitado · todos los Agents básicos
  ENTERPRISE: ilimitado · Agents avanzados · white-label · SLA 99.99%
```

### 4.5 Clean Architecture por Capa

```
DOMAIN LAYER (cero dependencias externas)
  Entities · Aggregates · Value Objects
  Domain Events · Repository Interfaces
        ↓ depende de
APPLICATION LAYER
  Use Cases (Commands/Queries)
  Application Services · Ports
        ↓ implementado por
INFRASTRUCTURE LAYER
  Repositorios PostgreSQL · Redis
  Event Publishers (Watermill) · LLM Client
  Notificaciones · Storage · PSP
        ↓ expuesto via
INTERFACES LAYER
  HTTP Handlers (Fiber) · Event Handlers
  Cron Jobs · Agent Trigger Handlers
```

---

## 5. STACK TECNOLÓGICO

### 5.1 Backend

| Componente | Tecnología | Versión | Propósito |
|---|---|---|---|
| Lenguaje | Go | 1.22+ | Backend principal |
| Web Framework | Fiber | v3.x | HTTP, routing, middleware |
| Query Builder | sqlc + pgx | latest | Queries type-safe |
| Message Broker | Watermill | latest | EDA pub/sub |
| Cache/Sessions | Redis | 7.x | Cache, rate limiting, sessions, colas de agentes |
| Config | Viper | latest | Multi-env |
| Logger | Zap | latest | Logging estructurado |
| Validator | validator/v10 | v10 | Validación de structs |
| Auth | JWE (go-jose/v2) | v2 | Tokens cifrados en cookies HttpOnly |
| Migrations | golang-migrate | latest | DB migrations versionadas |
| DI | wire | latest | Dependency injection |
| Testing | testify + gomock | latest | TDD |
| AI Provider | OpenAI / Anthropic | latest | LLM + Function Calling |
| Scheduler | robfig/cron | v3 | Cron jobs |
| Tracing | OpenTelemetry + Jaeger | latest | Trazas distribuidas por agente |

### 5.2 Base de Datos

```sql
-- PostgreSQL 16+ con extensiones:
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";     -- UUIDs
CREATE EXTENSION IF NOT EXISTS "pgcrypto";      -- Hash/encrypt
CREATE EXTENSION IF NOT EXISTS "pg_trgm";       -- Búsqueda fuzzy
CREATE EXTENSION IF NOT EXISTS "unaccent";      -- Sin tildes en búsqueda
CREATE EXTENSION IF NOT EXISTS "vector";        -- pgvector para embeddings AI
CREATE EXTENSION IF NOT EXISTS "pg_cron";       -- Cron jobs en DB
```

### 5.3 Infraestructura

| Componente | Tecnología | Propósito |
|---|---|---|
| Containerización | Docker + Compose | Dev y producción |
| Reverse Proxy | Traefik v3 | SSL, routing, load balancing |
| Storage | MinIO / S3 | Radiografías, documentos, imágenes |
| Métricas | Prometheus + Grafana | Métricas del sistema y agentes |
| CI/CD | GitHub Actions | Pipeline con coverage enforcement |
| Secrets | HashiCorp Vault | API keys LLM, tokens PSP |

---

## 6. AGENT-AS-A-SERVICE — FRAMEWORK CENTRAL

### 6.1 Interfaces y Tipos del Dominio Compartido

```go
// ── Contrato público de todo agente ──────────────────────────
type AgentService interface {
    Name()        AgentName
    Version()     string
    CanHandle(ctx context.Context, taskType TaskType) bool
    Enqueue(ctx context.Context, cmd EnqueueTaskCommand) (AgentTaskID, error)
    GetTask(ctx context.Context, id AgentTaskID) (*AgentTask, error)
    Cancel(ctx context.Context, id AgentTaskID, reason string) error
    GetMetrics(ctx context.Context, q MetricsQuery) (AgentMetrics, error)
}

// ── Aggregate: unidad de trabajo de un agente ────────────────
type AgentTask struct {
    ID              AgentTaskID
    AgentName       AgentName
    ClinicID        ClinicID
    TaskType        TaskType
    Status          AgentTaskStatus  // PENDING|QUEUED|RUNNING|WAITING_HUMAN|COMPLETED|FAILED|CANCELLED
    Priority        Priority         // LOW|NORMAL|HIGH|CRITICAL
    Input           json.RawMessage
    Output          *json.RawMessage
    ExecutionPlan   []PlannedAction
    Actions         []AgentAction    // tool calls ejecutados
    Reflections     []Reflection
    Memory          *AgentMemory
    EscalationInfo  *EscalationInfo
    RetryCount      int
    MaxRetries      int
    Deadline        *time.Time
    CorrelationID   string           // vincula con eventos de dominio
    DomainEvents    []DomainEvent
}

// ── Interfaz de Tool ──────────────────────────────────────────
type Tool interface {
    Name()        ToolName
    Description() string
    Schema()      ToolSchema         // JSON Schema para el LLM
    Execute(ctx context.Context, input json.RawMessage, agentCtx AgentContext) (json.RawMessage, error)
    RequiresPermission() Permission
}

// ── Escalación a humano ───────────────────────────────────────
type EscalationInfo struct {
    Reason      EscalationReason  // LOW_CONFIDENCE|AMOUNT_EXCEEDED|MAX_RETRIES|DISPUTE|EMERGENCY
    EscalatedAt time.Time
    EscalatedTo *UserID
    ResolvedAt  *time.Time
    HumanAction *string
    HumanNotes  *string
}

// ── Memoria persistente ───────────────────────────────────────
type AgentMemory struct {
    ID          AgentMemoryID
    AgentName   AgentName
    ClinicID    ClinicID
    SubjectID   string           // patient_id, clinic_id, etc.
    SubjectType string
    ShortTerm   map[string]any   // sesión actual
    LongTerm    []MemoryEntry    // embeddings en pgvector
    UpdatedAt   time.Time
}
```

### 6.2 Agent Orchestrator y Executor

```go
// Orchestrator: valida plan, verifica feature flags, encola el task
type AgentOrchestrator struct {
    registry    AgentRegistry
    taskRepo    AgentTaskRepository
    publisher   EventPublisher
    supervisor  AgentSupervisor
    featureFlag FeatureFlagService
}

func (o *AgentOrchestrator) EnqueueTask(ctx context.Context, cmd EnqueueTaskCommand) (AgentTaskID, error) {
    // 1. Verificar que el tenant tiene acceso al agente según su plan
    // 2. Verificar que el agente puede manejar ese TaskType
    // 3. Crear AgentTask (entidad de dominio)
    // 4. Persistir (Transactional Outbox)
    // 5. Publicar AgentTaskQueued
    // 6. Retornar ID
}

// Executor: corre el ciclo Perceive→Plan→Execute→Reflect
type AgentExecutor struct {
    llmClient   LLMClient
    toolReg     ToolRegistry
    memoryStore AgentMemoryRepository
    taskRepo    AgentTaskRepository
    publisher   EventPublisher
    tracer      trace.Tracer
}

func (e *AgentExecutor) Execute(ctx context.Context, task *AgentTask) error {
    ctx, span := e.tracer.Start(ctx, "agent.execute", /* attrs: agent, task_id, clinic_id */)
    defer span.End()
    // 1. PERCEIVE: cargar memoria relevante
    // 2. PLAN: LLM genera tool calls con system prompt del agente
    // 3. EXECUTE: ejecutar cada tool call, registrar AgentAction
    // 4. REFLECT: actualizar memoria, emitir métricas
}
```

### 6.3 Supervisor y Circuit Breakers

```go
// Políticas de retry por agente
var AgentRetryPolicies = map[AgentName]RetryPolicy{
    AgentScheduler:  {MaxRetries: 3, InitialInterval: 2 * time.Second,    Multiplier: 2.0},
    AgentCollector:  {MaxRetries: 5, InitialInterval: time.Minute,        Multiplier: 3.0},
    AgentInventory:  {MaxRetries: 3, InitialInterval: 5 * time.Minute,    Multiplier: 2.0},
    AgentDiagnostic: {MaxRetries: 2, InitialInterval: time.Second,        Multiplier: 1.5},
    AgentMarketing:  {MaxRetries: 3, InitialInterval: time.Hour,          Multiplier: 2.0},
    AgentAnalytics:  {MaxRetries: 2, InitialInterval: 30 * time.Second,   Multiplier: 2.0},
}

// Si LLM falla → agente se degrada gracefully (escala a humano)
// El sistema core (citas, historia, cobros) funciona sin agentes activos
```

---

## 7. MODELO DE DOMINIO (DDD)

### 7.1 Mapa de Bounded Contexts

```
── CORE DOMAIN ──────────────────────────────────────────────────

  CLINIC (Tenant)  ──  PATIENT  ──  APPOINTMENT
                           │               │
                       CLINICAL  ──  BILLING
                           
  INVENTORY    MARKETING

── AGENT DOMAIN ─────────────────────────────────────────────────

  AGENTS/SHARED  (AgentTask · Tool · AgentMemory · Escalation)
        │
        ├── SCHEDULER AGENT (BookingSession)
        ├── COLLECTOR AGENT (CollectionCampaign)
        ├── INVENTORY AGENT (ConsumptionForecast)
        ├── DIAGNOSTIC AGENT (XRayAnalysis)
        ├── MARKETING AGENT (RetentionCampaign)
        └── ANALYTICS AGENT (NaturalLanguageQuery · SafeSQL)

── PLATFORM ─────────────────────────────────────────────────────

  AUTH  ·  NOTIFICATION HUB  ·  ANALYTICS (Reportes)
```

### 7.2 Aggregates del Core Domain

```go
type Appointment struct {
    ID              AppointmentID
    ClinicID        ClinicID
    PatientID       PatientID
    DentistID       DentistID
    TreatmentIDs    []TreatmentID
    Status          AppointmentStatus    // SCHEDULED|CONFIRMED|CHECKED_IN|IN_PROGRESS|COMPLETED|CANCELLED|NO_SHOW
    ScheduledAt     time.Time
    Duration        time.Duration
    ChairID         ChairID
    Notes           string
    RemindersSent   []ReminderLog
    CheckInAt       *time.Time
    StartedAt       *time.Time
    CompletedAt     *time.Time
    CancellationReason *string
    NoShowPenalty   *Money
    Source          BookingSource        // WALK_IN|ONLINE|SCHEDULER_AGENT|PHONE|WHATSAPP
    AgentTaskID     *AgentTaskID         // task que creó esta cita
    DomainEvents    []DomainEvent
}

type Patient struct {
    ID              PatientID
    ClinicID        ClinicID
    PersonalInfo    PersonalInfo         // VO
    ContactInfo     ContactInfo          // VO
    MedicalHistory  MedicalHistory       // VO: alergias, medicamentos, condiciones
    InsuranceInfo   *InsuranceInfo       // VO
    LifetimeValue   Money
    ChurnRiskScore  PatientRiskScore     // AI calculado 0-1
    PLTVScore       Money
    NoShowCount     int
    LastVisit       *time.Time
    Status          PatientStatus        // ACTIVE|INACTIVE|PROSPECT|BLACKLISTED
    Tags            []Tag
    ConsentForms    []ConsentForm
    DomainEvents    []DomainEvent
}

type ClinicalRecord struct {
    ID              ClinicalRecordID
    ClinicID        ClinicID
    PatientID       PatientID
    AppointmentID   AppointmentID
    DentistID       DentistID
    Odontogram      Odontogram           // VO complejo: estado por pieza dental
    Diagnoses       []Diagnosis
    TreatmentPlan   *TreatmentPlan
    Prescriptions   []Prescription
    Attachments     []Attachment         // radiografías, fotos intraorales
    AIInsights      []AIInsight
    Vitals          *Vitals
    IsSigned        bool
    SignedAt        *time.Time
    SignedHash      string               // SHA-256 del contenido — append-only
    DomainEvents    []DomainEvent
}

type Invoice struct {
    ID              InvoiceID
    ClinicID        ClinicID
    PatientID       PatientID
    AppointmentID   *AppointmentID
    Items           []InvoiceItem
    Subtotal        Money
    Discounts       []Discount
    Taxes           []Tax
    Total           Money
    PaidAmount      Money
    BalanceDue      Money                // computed: total - paid
    Status          InvoiceStatus        // DRAFT|ISSUED|PARTIAL|PAID|OVERDUE|CANCELLED
    PaymentPlan     *PaymentPlan
    Payments        []Payment
    IssuedAt        time.Time
    DueDate         time.Time
    CollectionTasks []AgentTaskID        // tasks del CollectorAgent
    DomainEvents    []DomainEvent
}
```

---

## 8. REQUERIMIENTOS FUNCIONALES POR MÓDULO

### MÓDULO 1: GESTIÓN DE CLÍNICA (Tenant)

**RF-CLINIC-001:** Registro y onboarding completo en < 15 minutos con wizard guiado (8 pasos).

**RF-CLINIC-002:** Cada clínica configura:
- Datos legales (NIT/RUT, razón social, dirección fiscal)
- Múltiples sedes con inventario y agendas independientes
- Horarios por sede, día y odontólogo; excepciones (festivos, licencias)
- Sillas/boxes con nombre, equipo y especialidad
- Catálogo de tratamientos con precio, duración y consumibles
- Política de cancelación y no-show (penalización configurable)
- Porcentaje de comisión por odontólogo
- Plantillas de comunicación con variables dinámicas
- Logotipo, colores y personalización (white-label ENTERPRISE)

**RF-CLINIC-003:** Soporte de múltiples sedes con reportes consolidados.

**RF-CLINIC-004:** Gestión de personal por rol: Propietario, Administrador, Odontólogo, Asistente, Recepcionista, Contador.

**RF-CLINIC-005 (AaaS):** Panel de configuración de agentes por tenant: habilitación, límites de autonomía (montos, turnos, confianza mínima), horario de operación, tono e idioma.

---

### MÓDULO 2: GESTIÓN DE PACIENTES

**RF-PAT-001:** Registro completo según normativas locales de salud.

**RF-PAT-002:** Datos completos: personales, contacto, historia médica (alergias, enfermedades, medicamentos), seguro, consentimientos (Ley 1581/GDPR), referido por.

**RF-PAT-003:** Detección automática de duplicados (por documento y por nombre+fecha de nacimiento).

**RF-PAT-004:** Búsqueda fuzzy avanzada (pg_trgm): nombre, documento, teléfono, email, con filtros de estado, última visita, saldo pendiente.

**RF-PAT-005:** Cálculo automático de Patient Lifetime Value (PLTV) y Churn Risk Score (AI) actualizados tras cada interacción.

**RF-PAT-006:** Menores de edad con tutores/representantes legales vinculados.

**RF-PAT-007:** Portal del paciente: ver historial, agendar, pagar, actualizar datos, ver interacciones con agentes.

**RF-PAT-008 (AaaS):** Consentimiento explícito para interacción con agentes; preferencia de canal; opción opt-out por agente.

---

### MÓDULO 3: AGENDAMIENTO INTELIGENTE

**RF-AGD-001:** Agenda visual tipo calendario por odontólogo, sede y silla. Vistas: día, semana, mes.

**RF-AGD-002:** Validaciones automáticas al agendar: disponibilidad del odontólogo, disponibilidad de silla, duración del tratamiento vs espacio libre, especialidad requerida, conflictos con excepciones de horario.

**RF-AGD-003:** Tipos de citas soportados:
- Cita única
- Citas recurrentes (ortodoncia, controles)
- Citas encadenadas (ej: preparación + colocación de corona)
- Bloqueos de agenda (vacaciones, reuniones)
- Citas de emergencia (prioridad máxima, notificación inmediata)

**RF-AGD-004 (AaaS):** SchedulerAgent 24/7 (ver Sección 9).

**RF-AGD-005:** Sistema de recordatorios multicapa automatizados:
- T−72h: Recordatorio inicial (WhatsApp/Email)
- T−24h: Confirmación requerida (WhatsApp con botones Confirmar/Cancelar/Reagendar)
- T−2h: Recordatorio final (SMS)
- T−4h sin confirmar: Llamada de voz automatizada (AI voice)
- T+1h post-cita: Encuesta NPS

**RF-AGD-006:** Lista de espera con activación automática al cancelarse una cita.

**RF-AGD-007:** Check-in digital vía QR o PIN desde sala de espera.

**RF-AGD-008:** Cálculo y notificación de tiempo de espera estimado ante retrasos.

**RF-AGD-009:** Gestión de no-shows: registro automático, penalización configurable, historial visible al agendar, alerta al tercer no-show consecutivo.

---

### MÓDULO 4: HISTORIA CLÍNICA ELECTRÓNICA

**RF-CLI-001:** Historia clínica electrónica completa, append-only (sin modificación de registros ya firmados), con versioning.

**RF-CLI-002:** Odontograma interactivo digital: 32 piezas (adulto y decidua), estados por pieza (sano, caries, obturado, extraído, corona, implante, fractura, etc.), vista histórica evolutiva, exportación a PDF.

**RF-CLI-003:** Plan de tratamiento multi-fase: secuencia, prioridad, costo estimado por fase, generación de presupuesto con firma digital, seguimiento de avance.

**RF-CLI-004:** Prescripciones digitales: catálogo de medicamentos odontológicos, verificación de alergias del paciente, firma digital del odontólogo, PDF con código QR de verificación.

**RF-CLI-005:** Gestión de imágenes clínicas (radiografías, fotos intraorales): upload, anotaciones, comparativa múltiple, almacenamiento cifrado en MinIO.

**RF-CLI-006:** Consentimientos informados digitales: plantillas por tratamiento, firma digital del paciente (biométrica en tablet o SMS OTP), timestamp + hash de integridad.

**RF-CLI-007:** Notas de evolución por visita con timestamp, autor y soporte de dictado de voz.

**RF-CLI-008 (AaaS):** DiagnosticAgent como servicio (ver Sección 9): cada análisis es un `XRayAnalysis` con trazabilidad completa, feedback loop con el odontólogo, disclaimer médico obligatorio e inmutable.

---

### MÓDULO 5: FACTURACIÓN Y COBROS

**RF-BIL-001:** Generación automática de factura al completar una cita: ítems del tratamiento, aplicación de seguros (cálculo de copago), descuentos, impuestos por legislación local.

**RF-BIL-002:** Formas de pago: efectivo, tarjeta débito/crédito (Stripe/Wompi/MercadoPago), transferencia bancaria, seguro médico (cobro directo), planes de cuotas, combinación de múltiples métodos.

**RF-BIL-003:** Planes de pago: configuración de cuotas (número, frecuencia, tasa de interés), cobro automático tokenizado en fecha pactada, gestión de fallidos con reintentos.

**RF-BIL-004:** Integración con seguros: registro de pólizas y coberturas, cálculo automático de copago, generación y seguimiento de reclamación, conciliación automática.

**RF-BIL-005 (AaaS):** CollectorAgent como servicio (ver Sección 9).

**RF-BIL-006:** Reportes financieros: ingresos por período/odontólogo/tratamiento/sede, aging de cartera, proyección de ingresos, comisiones, cierre de caja diario.

**RF-BIL-007:** Facturación electrónica: integración con DIAN (Colombia), SAT (México), generación de comprobantes electrónicos y envío al paciente.

---

### MÓDULO 6: INVENTARIO Y PROVEEDORES

**RF-INV-001:** Catálogo de productos/insumos con código, categoría, unidad, stock mínimo/máximo, lotes, fechas de vencimiento, código de barras.

**RF-INV-002:** Movimientos: entrada por compra, salida por tratamiento (automática al completar cita), ajustes, traslados entre sedes, devoluciones.

**RF-INV-003 (AaaS):** InventoryAgent como servicio (ver Sección 9).

**RF-INV-004:** Gestión de proveedores: catálogo, condiciones comerciales, órdenes de compra con aprobación por monto, recepción con verificación, evaluación de proveedores.

**RF-INV-005:** Alertas automáticas: stock crítico/bajo, vencimiento próximo (30 días), OC pendientes de aprobación.

---

### MÓDULO 7: MARKETING Y RETENCIÓN (CRM)

**RF-MKT-001:** CRM con segmentación dinámica, historial de interacciones, scoring automático (valor, churn risk, potencial de upgrade).

**RF-MKT-002 (AaaS):** MarketingAgent como servicio (ver Sección 9).

**RF-MKT-003:** Campañas multicanal: WhatsApp Business API, SMS (Twilio), Email (SendGrid), Push (FCM/APNs). Métricas: envíos, entregas, aperturas, clics, conversiones.

**RF-MKT-004:** Programa de referidos: código único por paciente, tracking de conversiones, asignación automática del beneficio al primer pago.

**RF-MKT-005:** Solicitud automática de reseñas (Google, Facebook) solo a pacientes con rating interno ≥ 4.

**RF-MKT-006:** NPS automático post-cita con dashboard en tiempo real. Detractores identificados y notificados al gerente.

---

### MÓDULO 8: ANALYTICS Y REPORTES

**RF-ANL-001:** Dashboard ejecutivo en tiempo real: ingresos día/semana/mes, citas completadas/canceladas/no-show, tasa de ocupación de sillas, nuevos vs recurrentes, top tratamientos, sala de espera.

**RF-ANL-002:** Reportes operativos: productividad por odontólogo, rendimiento por sede, análisis de tratamientos, análisis de cancelaciones.

**RF-ANL-003 (AaaS):** AnalyticsAgent como servicio (ver Sección 9).

**RF-ANL-004:** Exportación: PDF, Excel, CSV. Integración con Google Data Studio / Power BI.

---

### MÓDULO 9: AGENT CONTROL PLANE

**RF-ACP-001:** Panel de control de agentes por clínica: AgentTasks activos/pendientes/fallidos, métricas en tiempo real, escalaciones pendientes.

**RF-ACP-002:** Escalation Inbox: bandeja de entrada para intervención humana con contexto completo. Acciones: Aprobar, Rechazar, Modificar y continuar. SLA configurable.

**RF-ACP-003:** Configuración de agentes: habilitar/deshabilitar, límites de autonomía, horario, tono.

**RF-ACP-004:** Observabilidad de agentes: métricas de tasks/hora, tasa de éxito, tokens consumidos, costo LLM, alertas de umbrales.

---

### MÓDULO 10: SUPERADMIN + SUSCRIPCIONES SAAS

**RF-ADM-001:** Panel global (DentalOS staff): gestión de tenants, monitoreo de uso, soporte técnico.

**RF-ADM-002:** Stripe Billing: selección/cambio de plan, historial de pagos, métricas de uso por tenant.

**RF-ADM-003:** Feature flags de agentes por plan; tracking de tokens LLM consumidos por tenant.

---

## 9. DISEÑO DE LOS 6 AGENTES DE IA

### 9.1 SchedulerAgent — Agendamiento 24/7

```
TRIGGER: Mensaje entrante (WhatsApp / SMS / Web Widget)
OBJETIVO: Agendar, confirmar, cancelar y reagendar citas autónomamente

AGGREGATE PROPIO: BookingSession
  ├── Conversación completa (historial de turnos)
  ├── IntentDetected: BOOK|CANCEL|RESCHEDULE|INFO|EMERGENCY
  ├── ProposedSlots[]
  ├── SelectedSlot
  └── Status: ACTIVE|CONFIRMED|CANCELLED|ESCALATED|EXPIRED

TOOLS DISPONIBLES:
  get_available_slots      → AppointmentService (vía puerto)
  book_appointment         → AppointmentService
  cancel_appointment       → AppointmentService
  reschedule_appointment   → AppointmentService
  get_patient_by_phone     → PatientService
  create_patient           → PatientService
  add_to_waitlist          → AppointmentService
  send_confirmation        → NotificationService
  escalate_to_human        → EscalationService

REGLAS DE ESCALACIÓN:
  emergency_keyword_detected → EscalationEmergency (inmediato)
  patient_distress_detected  → EscalationEmergency
  max_turns > 8              → EscalationMaxRetries
  confidence < 0.4           → EscalationLowConfidence

MODO SHADOW (onboarding):
  El agente procesa → un humano confirma antes de crear la cita
  Permite al equipo ganar confianza antes de activar autonomía total
```

### 9.2 CollectorAgent — Cobranza Inteligente

```
TRIGGER: dental.core.billing.invoice_overdue + Cron 9:00 AM
OBJETIVO: Maximizar recuperación de cartera con mínima fricción

AGGREGATE PROPIO: CollectionCampaign
  ├── Estrategia calculada por: aging_days + PLTV del paciente
  ├── Activities[] (historial de intentos)
  ├── PaymentNegotiation (si el paciente negocia)
  └── Status: ACTIVE|RESOLVED|ESCALATED|PAUSED

ESTRATEGIA ESCALONADA:
  Día 1–7:   FRIENDLY  · WhatsApp · link de pago · ofrece plan de cuotas
  Día 8–21:  FORMAL    · WhatsApp + SMS · tono formal · propone cuotas
  Día 22–45: URGENT    · todos los canales · urgencia · última oportunidad
  Día 45+:   Escalación a humano con dossier completo

PERSONALIZACIÓN POR PLTV:
  Paciente VIP: más flexible en plazos y condiciones de plan de pago
  Paciente nuevo: proceso estándar, no agredir la relación

TOOLS:
  get_overdue_invoices · get_patient_payment_history
  send_payment_reminder · create_payment_plan
  apply_partial_payment · generate_payment_link
  flag_for_human · negotiate_via_chat

MÉTRICAS PROPIAS:
  tasa de recuperación por canal y template
  días promedio de resolución
  ROI por campaña · tasa de planes de pago cumplidos
```

### 9.3 InventoryAgent — Gestión Predictiva de Stock

```
TRIGGER: dental.core.inventory.stock_low + Cron 7:00 AM
OBJETIVO: Cero stockouts sin capital inmovilizado en exceso

AGGREGATE PROPIO: ConsumptionForecast
  ├── Proyección 14 días: citas agendadas × insumos por tratamiento
  ├── Brechas identificadas (stock actual < proyectado + seguridad)
  ├── PurchaseRecommendations[] con EOQ calculado
  └── SupplierComparison (precio × fiabilidad de entrega)

LÓGICA DIARIA:
  1. Consulta stock actual por ubicación
  2. Proyecta consumo próximos 14 días (agenda × catálogo de consumibles)
  3. Calcula brechas: stock_actual − consumo_proyectado
  4. Si brecha < 0: genera OC con cantidad EOQ
  5. Selecciona proveedor por score (precio + tiempo de entrega histórico)
  6. Si monto < umbral configurable: OC automática + notificación al gerente
  7. Si monto ≥ umbral: requiere aprobación humana en el inbox

ALERTAS:
  Stock crítico (<48h): WhatsApp inmediato al gerente
  Stock bajo (<mínimo): Email diario consolidado
  Vencimiento próximo: Email semanal con lista y sugerencia de uso prioritario

TOOLS:
  get_current_stock · get_upcoming_appointments
  estimate_consumption · create_purchase_order
  compare_suppliers · alert_expiring_products
  suggest_stock_redistribution (entre sedes)
```

### 9.4 DiagnosticAgent — Asistencia Clínica

```
TRIGGER: dental.core.clinical.xray_uploaded + clinical.record.opened
OBJETIVO: Asistir al odontólogo con contexto clínico e insights, NO diagnosticar

AGGREGATE PROPIO: XRayAnalysis
  ├── Findings[] con confidence por hallazgo
  ├── Disclaimer (OBLIGATORIO, inmutable, no configurable)
  ├── ValidatedBy / ValidatedAt / ValidationNotes (feedback del odontólogo)
  └── FeedbackLoop: las validaciones mejoran futuros análisis

DISCLAIMER OBLIGATORIO (Value Object inmutable):
  "Este análisis es una herramienta de apoyo generada por IA.
   El diagnóstico final es responsabilidad exclusiva del profesional
   odontológico tratante. No sustituye el criterio clínico profesional."

CAPACIDADES:
  · Análisis radiográfico: detección asistida de caries, periapical, cálculo
  · Resumen de historial relevante al contexto actual
  · Alerta automática de alergias al prescribir medicamentos
  · Sugerencias de tratamientos basadas en diagnóstico + evidencia clínica (RAG)
  · Transcripción y estructuración de notas por voz
  · Búsqueda semántica en el historial del paciente (pgvector)

TOOLS:
  analyze_xray (OpenAI Vision) · get_patient_history
  check_drug_interactions · suggest_treatments
  transcribe_voice · search_clinical_knowledge (RAG)

REGLA DE VALIDACIÓN:
  El odontólogo debe aceptar, rechazar o modificar CADA hallazgo.
  Sin validación humana, el análisis se muestra como "pendiente de revisión".
```

### 9.5 MarketingAgent — Retención Proactiva

```
TRIGGER: Cron dominical 22:00 + patient.birthday + patient.inactive_detected
OBJETIVO: Maximizar valor del ciclo de vida del paciente

AGGREGATE PROPIO: RetentionCampaign
  ├── Segmento: VIP|ACTIVO|EN_RIESGO|INACTIVO|PERDIDO
  ├── CampaignVariants[] (A/B testing formal)
  ├── PersonalizedMessages[] generados por LLM
  └── Performance: open rate, click rate, conversion, ROI

SEGMENTACIÓN AUTOMÁTICA SEMANAL:
  VIP:      PLTV > umbral · recurrentes · NPS ≥ 9
  Activo:   última visita < 3 meses
  En riesgo: última visita 3–6 meses
  Inactivo: última visita > 6 meses
  Perdido:  > 12 meses sin respuesta a 2+ campañas

CAMPAÑAS AUTOMÁTICAS:
  Cumpleaños:         D−3 aviso · D=0 oferta · D+3 recordatorio suave
  Inactivo 90 días:   "Te extrañamos" con oferta de valoración
  Inactivo 180 días:  descuento + urgencia (cupos limitados)
  Plan incompleto:    recordatorio con consecuencias clínicas
  Post-tratamiento:   seguimiento T+7d y T+30d
  Aniversario:        X años como paciente + sorpresa

A/B TESTING FORMAL:
  El agente genera 2 variantes de mensaje, envía a sub-muestras,
  mide conversión a las 48h y duplica al mensaje ganador.

TOOLS:
  get_at_risk_patients · get_pending_treatment_plans
  send_personalized_campaign · generate_reactivation_message (LLM)
  get_birthday_patients · create_referral_offer
  get_campaign_performance · evaluate_ab_test
```

### 9.6 AnalyticsAgent — Inteligencia de Negocio

```
TRIGGER: Consulta HTTP en lenguaje natural + Cron lunes 8:00 AM
OBJETIVO: Democratizar el acceso a insights de negocio

AGGREGATE PROPIO: NaturalLanguageQuery
  ├── Question (texto libre del usuario)
  ├── GeneratedSQL (SafeSQL — validado: solo SELECT + filtro clinic_id)
  ├── Results (datos de la query)
  ├── Answer (respuesta en lenguaje natural)
  └── ChartData (opcional para visualización)

REGLAS ESTRICTAS DE SEGURIDAD:
  · Solo SELECT — rechaza DML/DDL sin excepción
  · Siempre filtra por clinic_id (doble validación: app + RLS)
  · Queries siempre van a read-replica, nunca a primaria
  · Toda query generada se persiste para auditoría

CAPACIDADES:
  · Traducción lenguaje natural → SQL seguro
  · "¿cuál fue mi ingreso del mes pasado comparado con el anterior?"
  · "¿qué odontólogo tuvo más no-shows esta semana?"
  · Detección automática de anomalías
  · Predicción de ingresos (modelo estadístico + LLM)
  · Comparativas de períodos

INFORME SEMANAL AUTOMÁTICO (lunes 8:00 AM → email al propietario):
  · Resumen de semana vs semana anterior
  · Top 3 logros + Top 3 áreas de mejora
  · KPIs fuera de rango con alertas
  · Recomendaciones accionables

TOOLS:
  query_metrics · generate_forecast · detect_anomalies
  compare_periods · get_top_performers · export_report
```

---

## 10. REQUERIMIENTOS NO FUNCIONALES

### 10.1 Rendimiento

```
RNF-PERF-001: Endpoints core (citas, pacientes, historia) < 200ms p95
RNF-PERF-002: Búsquedas fuzzy < 500ms p99
RNF-PERF-003: AgentTask enqueue (operación async) < 50ms
RNF-PERF-004: Ejecución de AgentTask < 5s p95 (excluye análisis de imagen)
RNF-PERF-005: DiagnosticAgent análisis de radiografía < 15s p95
RNF-PERF-006: Sincronización de agenda en tiempo real < 500ms (WebSocket)
RNF-PERF-007: AnalyticsAgent queries < 3s p95
```

### 10.2 Disponibilidad y Resiliencia

```
RNF-AVL-001: SLA 99.9% para plan PRO (< 8.7h downtime/año)
RNF-AVL-002: SLA 99.99% para plan ENTERPRISE (< 52min/año)
RNF-AVL-003: Zero downtime deployments (blue-green)
RNF-AVL-004: RTO < 4 horas · RPO < 1 hora
RNF-AVL-005: Si el LLM falla, el agente escala a humano — el sistema core
              continúa operando sin agentes activos
RNF-AVL-006: Backups automáticos PostgreSQL cada hora, retenidos 30 días
RNF-AVL-007: Modo offline para historia clínica (lectura)
RNF-AVL-008: Circuit breaker por agente: falla → OPEN → degradación graceful
```

### 10.3 Seguridad

```
RNF-SEC-001: TLS 1.3 en todos los datos en tránsito
RNF-SEC-002: AES-256 para datos en reposo (imágenes clínicas, backups)
RNF-SEC-003: JWE RS256 en Secure HttpOnly Cookies (SameSite=Strict)
RNF-SEC-004: 2FA obligatorio para roles ADMIN y OWNER (TOTP)
RNF-SEC-005: Rate limiting por IP y por usuario (sliding window en Redis)
RNF-SEC-006: OWASP Top 10 mitigado y documentado
RNF-SEC-007: Audit log de TODAS las acciones: humanas Y de agentes
RNF-SEC-008: RLS en PostgreSQL — ningún agente accede a datos fuera de su clinic_id
RNF-SEC-009: SQL generado por AnalyticsAgent: validación en capa app + RLS en DB
RNF-SEC-010: API keys LLM en Vault — nunca en código ni en variables de entorno planas
RNF-SEC-011: PII en logs de agentes está masked (solo IDs, nunca datos en claro)
RNF-SEC-012: GDPR/Ley 1581: derecho al olvido incluye AgentTask, AgentMemory,
              BookingSession del paciente
RNF-SEC-013: Sesiones con refresh token rotation (RTR)
RNF-SEC-014: IP allowlist configurable por tenant ENTERPRISE
```

### 10.4 Observabilidad de Agentes

```
RNF-OBS-001: Cada AgentTask tiene span OpenTelemetry con:
             agent_name · task_id · clinic_id · task_type · tokens_used
RNF-OBS-002: Cada AgentAction (tool call) tiene span hijo propio
RNF-OBS-003: Métricas Prometheus por agente:
             agent_tasks_total{agent, status, clinic_plan}
             agent_tokens_used_total{agent, model}
             agent_escalations_total{agent, reason}
             agent_task_duration_seconds{agent, task_type}
RNF-OBS-004: Alerta si tasa de escalación > 20% en ventana de 1 hora
RNF-OBS-005: Dashboard Grafana dedicado por agente
```

### 10.5 Cumplimiento Normativo

```
RNF-COMP-001: Ley 1581 (Colombia) / GDPR: consentimiento explícito, derecho al olvido
RNF-COMP-002: Historia clínica electrónica: append-only, firma digital, trazabilidad completa
RNF-COMP-003: Retención de datos clínicos mínimo 5 años post-alta
RNF-COMP-004: Exportación de historia en formato estándar (HL7/PDF)
RNF-COMP-005: Consentimiento explícito y auditado para comunicaciones de marketing
RNF-COMP-006: Disclaimer médico DiagnosticAgent: obligatorio, no configurable, en todo output
```

### 10.6 Escalabilidad

```
RNF-SCA-001: Arquitectura stateless — escala horizontal sin fricción
RNF-SCA-002: Read replicas de PostgreSQL para queries de reportes y AnalyticsAgent
RNF-SCA-003: CDN para assets estáticos e imágenes clínicas
RNF-SCA-004: Agent Runner escala independientemente de la API
RNF-SCA-005: Cobertura de tests ≥ 90% domain layer, ≥ 85% application layer
```

---

## 11. ARQUITECTURA EDA CON WATERMILL

### 11.1 Taxonomía de Topics

```go
// Nomenclatura: dental.{domain}.{aggregate}.{event}

// ── CORE DOMAIN EVENTS ──────────────────────────────────────────────
TopicAppointmentScheduled  = "dental.core.appointment.scheduled"
TopicAppointmentConfirmed  = "dental.core.appointment.confirmed"
TopicAppointmentCheckedIn  = "dental.core.appointment.checked_in"
TopicAppointmentStarted    = "dental.core.appointment.started"
TopicAppointmentCompleted  = "dental.core.appointment.completed"
TopicAppointmentCancelled  = "dental.core.appointment.cancelled"
TopicAppointmentNoShow     = "dental.core.appointment.no_show"
TopicPatientCreated        = "dental.core.patient.created"
TopicPatientInactive       = "dental.core.patient.inactive_detected"
TopicClinicalRecordUpdated = "dental.core.clinical.record_updated"
TopicXRayUploaded          = "dental.core.clinical.xray_uploaded"
TopicInvoiceCreated        = "dental.core.billing.invoice_created"
TopicInvoicePaid           = "dental.core.billing.invoice_paid"
TopicInvoiceOverdue        = "dental.core.billing.invoice_overdue"
TopicStockLow              = "dental.core.inventory.stock_low"
TopicStockCritical         = "dental.core.inventory.stock_critical"

// ── AGENT EVENTS ────────────────────────────────────────────────────
TopicAgentTaskQueued       = "dental.agent.task.queued"
TopicAgentTaskCompleted    = "dental.agent.task.completed"
TopicAgentTaskFailed       = "dental.agent.task.failed"
TopicAgentEscalated        = "dental.agent.task.escalated"
TopicAgentDelegation       = "dental.agent.delegation.requested"

// ── PLATFORM EVENTS ─────────────────────────────────────────────────
TopicNotificationRequired  = "dental.platform.notification.required"
TopicMessageReceived       = "dental.platform.communication.message_received"
TopicTenantCreated         = "dental.platform.tenant.created"
```

### 11.2 Flujo de Eventos — Cita Completada

```
dental.core.appointment.completed
    │
    ├──► InvoiceGenerator           → Crea factura borrador automáticamente
    ├──► ReminderScheduler          → Cancela recordatorios pendientes
    ├──► PatientActivityUpdater     → Actualiza PLTV, last_visit_at
    ├──► InventoryConsumer          → Descuenta insumos del tratamiento
    ├──► NPSScheduler               → Programa encuesta NPS T+1h
    └──► [AgentOrchestrator]
            ├─► MarketingAgent      ← "seguimiento post-cita para patient_id"
            └─► AnalyticsAgent      ← "actualizar métricas del día"

dental.core.billing.invoice_overdue
    │
    ├──► [AgentOrchestrator]
    │       └─► CollectorAgent      ← Crea CollectionCampaign, inicia ciclo
    └──► PatientRiskUpdater         → Incrementa churn risk score

dental.core.appointment.no_show
    │
    ├──► WaitlistActivator          → Notifica lista de espera
    ├──► PatientRiskUpdater         → Registra no-show en perfil
    └──► [AgentOrchestrator] (si hay penalización)
            └─► CollectorAgent      ← Cobro automático de penalización

dental.core.clinical.xray_uploaded
    │
    └──► [AgentOrchestrator]
            └─► DiagnosticAgent     ← Analiza imagen → XRayAnalysis → notifica odontólogo

dental.platform.communication.message_received  (WhatsApp/SMS entrante)
    │
    └──► [AgentOrchestrator]
            └─► SchedulerAgent      ← Crea BookingSession, inicia conversación
```

### 11.3 Transactional Outbox Pattern

```go
// Todos los eventos de dominio se persisten en outbox_events DENTRO
// de la misma transacción de negocio → garantiza at-least-once delivery

type OutboxRelay struct {
    db        *pgxpool.Pool
    publisher watermill.Publisher
    interval  time.Duration  // 500ms
}

// Retry policy: exponencial con jitter
// 1s → 5s → 30s → 5min → 30min (max 5 intentos)
// Después → DLQ + alerta a ops
```

---

## 12. SEGURIDAD: JWE, ROLES Y PERMISOS

### 12.1 Modelo de Autenticación

```go
type JWTClaims struct {
    Sub              string    `json:"sub"`          // user_id
    Iss              string    `json:"iss"`          // "dentalos"
    Aud              []string  `json:"aud"`          // ["api"]
    Exp              int64     `json:"exp"`
    Iat              int64     `json:"iat"`
    Jti              string    `json:"jti"`          // para revocación
    ClinicID         string    `json:"clinic_id"`
    BranchID         *string   `json:"branch_id,omitempty"`
    Role             string    `json:"role"`
    Permissions      []string  `json:"perms"`
    TenantPlan       string    `json:"plan"`
    SessionID        string    `json:"session_id"`
    AgentPermissions []string  `json:"agent_perms,omitempty"` // qué agentes puede configurar
}

// Access Token:  JWE RS256 · 15 min · Secure HttpOnly Cookie
// Refresh Token: JWE RS256 · 7-30 días · Rotation en cada uso (RTR)
```

### 12.2 Matriz de Permisos

```go
var PermissionMatrix = map[string][]string{
    "SUPER_ADMIN": {"*:*"},

    "CLINIC_OWNER": {
        "appointment:*", "patient:*", "clinical_record:*",
        "invoice:*", "inventory:*", "user:*", "report:*",
        "clinic_config:*", "marketing:*", "analytics:*",
        "agent:view:*", "agent:configure:*", "agent:escalation:resolve:*",
    },

    "CLINIC_ADMIN": {
        "appointment:*", "patient:*", "clinical_record:read",
        "invoice:*", "inventory:*", "user:read", "user:update",
        "report:*", "clinic_config:update", "marketing:*",
        "agent:view:*", "agent:escalation:resolve:*",
    },

    "DENTIST": {
        "appointment:read", "appointment:update:own",
        "patient:read", "patient:update:clinical",
        "clinical_record:*:own_patients",
        "prescription:*:own",
        "report:read:own",
        "agent:view:diagnostic", "agent:feedback:diagnostic",
    },

    "RECEPTIONIST": {
        "appointment:*", "patient:read", "patient:create", "patient:update:contact",
        "invoice:read", "invoice:create", "invoice:update:payment",
        "communication:*", "waitlist:*",
        "agent:view:scheduler", "agent:escalation:resolve:scheduler",
    },

    "DENTAL_ASSISTANT": {
        "appointment:read", "patient:read",
        "clinical_record:read", "clinical_record:assist",
        "inventory:read", "inventory:update:consumption",
    },

    "ACCOUNTANT": {
        "invoice:*", "report:financial:*",
        "inventory:read", "supplier:read",
    },

    "PATIENT": {
        "appointment:read:own", "appointment:create:self",
        "invoice:read:own", "invoice:pay:own",
        "patient:read:self", "patient:update:contact:self",
        "clinical_record:read:basic:own",
        "agent:opt_out:*",
    },
}
```

### 12.3 Row-Level Security (PostgreSQL)

```sql
-- Patrón aplicado a TODAS las tablas del sistema
ALTER TABLE appointments ENABLE ROW LEVEL SECURITY;

-- Aislamiento base por tenant
CREATE POLICY tenant_isolation ON appointments
    USING (clinic_id = current_setting('app.clinic_id')::uuid);

-- El middleware Go configura el contexto antes de cada query:
func SetRLSContext(db *pgx.Conn, claims JWTClaims) error {
    _, err := db.Exec(ctx, `
        SELECT
            set_config('app.clinic_id', $1, true),
            set_config('app.user_id',   $2, true),
            set_config('app.role',      $3, true),
            set_config('app.branch_id', $4, true)
    `, claims.ClinicID, claims.Sub, claims.Role, claims.BranchID)
    return err
}

-- Los agentes usan rol especial 'AGENT' con RLS igual de estricto
-- SET LOCAL app.agent_name = 'scheduler';
```

### 12.4 Rate Limiting

```go
var RateLimits = map[string]RateLimit{
    "public":           {Requests: 20,   Window: time.Minute},
    "auth.login":       {Requests: 5,    Window: time.Minute},
    "auth.reset":       {Requests: 3,    Window: time.Hour},
    "api.default":      {Requests: 120,  Window: time.Minute},
    "api.search":       {Requests: 60,   Window: time.Minute},
    "api.reports":      {Requests: 10,   Window: time.Minute},
    "api.ai_agent":     {Requests: 30,   Window: time.Minute},
    "webhook.incoming": {Requests: 1000, Window: time.Minute},
}
```

---

## 13. ESTÁNDAR DE RESPUESTA DE API

### 13.1 Envelope Unificado

```go
// Respuesta exitosa
type SuccessResponse struct {
    Success   bool        `json:"success"`        // siempre true
    Data      interface{} `json:"data"`
    Meta      *Meta       `json:"meta,omitempty"` // paginación
    RequestID string      `json:"request_id"`
    Timestamp time.Time   `json:"timestamp"`
}

// Respuesta de error
type ErrorResponse struct {
    Success   bool        `json:"success"`        // siempre false
    Error     ErrorDetail `json:"error"`
    RequestID string      `json:"request_id"`
    Timestamp time.Time   `json:"timestamp"`
}

type ErrorDetail struct {
    Code    string       `json:"code"`
    Message string       `json:"message"`
    Details []FieldError `json:"details,omitempty"`
    TraceID string       `json:"trace_id,omitempty"`
}

type Meta struct {
    Page       int   `json:"page"`
    PageSize   int   `json:"page_size"`
    Total      int64 `json:"total"`
    TotalPages int   `json:"total_pages"`
    HasNext    bool  `json:"has_next"`
    HasPrev    bool  `json:"has_prev"`
}
```

### 13.2 Códigos de Error

```go
const (
    // Auth
    ErrAuthInvalidCredentials = "AUTH_001"
    ErrAuthTokenExpired       = "AUTH_002"
    ErrAuthInsufficientPerms  = "AUTH_004"
    ErrAuth2FARequired        = "AUTH_005"
    ErrAuthAccountLocked      = "AUTH_006"

    // Validación
    ErrValidationFailed       = "VAL_001"
    ErrValidationRequired     = "VAL_002"

    // Recursos
    ErrNotFound               = "RES_001"
    ErrConflict               = "RES_002"

    // Negocio core
    ErrAppointmentConflict    = "BUS_001"
    ErrPatientBlacklisted     = "BUS_003"
    ErrInvoicePaid            = "BUS_004"
    ErrInsufficientStock      = "BUS_005"
    ErrSlotAlreadyBooked      = "BUS_007"
    ErrPlanLimitReached       = "BUS_008"

    // Agentes
    ErrAgentNotAvailable      = "AGT_001" // plan no incluye este agente
    ErrAgentCircuitOpen       = "AGT_002" // circuit breaker abierto
    ErrAgentTaskNotFound      = "AGT_003"
    ErrAgentMaxConcurrent     = "AGT_004"
    ErrAgentOptedOut          = "AGT_005" // paciente hizo opt-out
    ErrAgentEscalationRequired= "AGT_006"

    // Sistema
    ErrInternalServer         = "SYS_001"
    ErrRateLimit              = "SYS_003"
)
```

### 13.3 HTTP Status Codes

```
200 OK           → GET exitoso, acción completada
201 Created      → POST exitoso, recurso creado
202 Accepted     → Tarea de agente encolada (async)
204 No Content   → DELETE exitoso
400 Bad Request  → Error de validación
401 Unauthorized → Sin autenticación o token inválido
403 Forbidden    → Sin permisos suficientes
404 Not Found    → Recurso no existe
409 Conflict     → Conflicto de estado (slot ocupado, etc.)
429 Too Many     → Rate limit excedido
500 Internal     → Error no controlado
503 Unavailable  → Servicio dependiente caído
```

---

## 14. INFRAESTRUCTURA: DOCKER Y CRON JOBS

### 14.1 Docker Compose

```yaml
version: '3.9'

services:
  # ── API Gateway ─────────────────────────────────────────────
  api:
    build: { context: ., dockerfile: docker/api/Dockerfile }
    ports: ["3000:3000"]
    depends_on:
      postgres: { condition: service_healthy }
      redis:    { condition: service_healthy }
    restart: unless-stopped
    labels:
      - "traefik.enable=true"
      - "traefik.http.routers.api.rule=Host(`api.dentalos.app`)"
      - "traefik.http.routers.api.tls.certresolver=letsencrypt"
    deploy:
      resources: { limits: { cpus: '2.0', memory: 512M } }

  # ── Agent Runner ─────────────────────────────────────────────
  agent-runner:
    build: { context: ., dockerfile: docker/agent-runner/Dockerfile }
    environment:
      - AGENT_CONCURRENCY=10
      - AGENT_NAMES=scheduler,collector,inventory,diagnostic,marketing,analytics
    depends_on: [postgres, redis]
    restart: unless-stopped
    deploy:
      replicas: 2
      resources: { limits: { cpus: '2.0', memory: 1G } }

  # ── Event Worker (Watermill consumers) ───────────────────────
  worker:
    build: { context: ., dockerfile: docker/worker/Dockerfile }
    depends_on: [postgres, redis]
    restart: unless-stopped
    deploy:
      replicas: 2
      resources: { limits: { cpus: '1.0', memory: 256M } }

  # ── Scheduler (Cron) ─────────────────────────────────────────
  scheduler:
    build: { context: ., dockerfile: docker/scheduler/Dockerfile }
    depends_on: [postgres, redis]
    restart: unless-stopped
    deploy:
      replicas: 1   # Usa distributed lock Redis para evitar doble ejecución
      resources: { limits: { cpus: '0.5', memory: 128M } }

  # ── PostgreSQL + pgvector ─────────────────────────────────────
  postgres:
    image: pgvector/pgvector:pg16
    environment:
      POSTGRES_DB: dentalos
      POSTGRES_USER: dentalos_user
      POSTGRES_PASSWORD_FILE: /run/secrets/db_password
    volumes:
      - postgres_data:/var/lib/postgresql/data
      - ./docker/postgres/init.sql:/docker-entrypoint-initdb.d/init.sql
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U dentalos_user"]
      interval: 10s
    restart: unless-stopped
    secrets: [db_password]

  postgres_replica:
    image: pgvector/pgvector:pg16
    environment: { POSTGRES_MASTER_HOST: postgres }
    depends_on: [postgres]
    restart: unless-stopped

  # ── Redis ─────────────────────────────────────────────────────
  redis:
    image: redis:7-alpine
    command: redis-server --requirepass ${REDIS_PASSWORD} --appendonly yes
    volumes: [redis_data:/data]
    healthcheck: { test: ["CMD", "redis-cli", "ping"] }
    restart: unless-stopped
    deploy: { resources: { limits: { memory: 512M } } }

  # ── MinIO ─────────────────────────────────────────────────────
  minio:
    image: minio/minio:latest
    command: server /data --console-address ":9001"
    volumes: [minio_data:/data]
    restart: unless-stopped

  # ── Traefik ───────────────────────────────────────────────────
  traefik:
    image: traefik:v3
    ports: ["80:80", "443:443"]
    volumes:
      - /var/run/docker.sock:/var/run/docker.sock:ro
      - traefik_data:/acme.json
    restart: unless-stopped

  # ── Observabilidad ────────────────────────────────────────────
  prometheus: { image: prom/prometheus:latest }
  grafana:    { image: grafana/grafana:latest }
  jaeger:     { image: jaegertracing/all-in-one:latest, ports: ["16686:16686"] }

volumes:
  postgres_data: redis_data: minio_data: traefik_data:

secrets:
  db_password: { file: ./secrets/db_password.txt }
```

### 14.2 Cron Jobs Schedule

```go
func RegisterJobs(scheduler *cron.Cron, deps Dependencies) {
    withLock := func(name string, fn cron.FuncJob) cron.FuncJob {
        return jobs.WithDistributedLock(deps.Redis, name, fn) // evita doble ejecución
    }

    // ── RECORDATORIOS ──────────────────────────────────────────────
    scheduler.AddFunc("*/15 * * * *", withLock("reminders-72h",   jobs.SendReminders72h(deps)))
    scheduler.AddFunc("*/15 * * * *", withLock("reminders-24h",   jobs.SendConfirmationRequests(deps)))
    scheduler.AddFunc("*/30 * * * *", withLock("reminders-2h",    jobs.SendLastMinuteReminders(deps)))
    scheduler.AddFunc("*/5  * * * *", withLock("detect-noshows",  jobs.DetectNoShows(deps)))
    scheduler.AddFunc("0   * * * *",  withLock("nps-surveys",     jobs.SendPostVisitSurveys(deps)))

    // ── AGENTES (encolan AgentTasks) ───────────────────────────────
    scheduler.AddFunc("0 9 * * *", withLock("collector-daily",
        jobs.EnqueueAgentTask(deps, agent.Collector, "daily_collection_run", nil)))

    scheduler.AddFunc("0 7 * * *", withLock("inventory-daily",
        jobs.EnqueueAgentTask(deps, agent.Inventory, "daily_analysis", nil)))

    scheduler.AddFunc("0 22 * * 0", withLock("marketing-weekly",
        jobs.EnqueueAgentTask(deps, agent.Marketing, "weekly_campaign_prep", nil)))

    scheduler.AddFunc("0 8 * * 1", withLock("analytics-weekly",
        jobs.EnqueueAgentTask(deps, agent.Analytics, "weekly_report", nil)))

    scheduler.AddFunc("0 9 * * *", withLock("birthday-campaigns",
        jobs.EnqueueAgentTask(deps, agent.Marketing, "birthday_campaigns", nil)))

    // ── FACTURACIÓN ────────────────────────────────────────────────
    scheduler.AddFunc("0 8  * * *", withLock("mark-overdue",     jobs.MarkOverdueInvoices(deps)))
    scheduler.AddFunc("0 10 * * *", withLock("auto-payments",    jobs.ProcessScheduledPayments(deps)))
    scheduler.AddFunc("0 23 * * *", withLock("daily-closing",    jobs.DailyClosing(deps)))
    scheduler.AddFunc("0 10 * * *", withLock("insurance-followup", jobs.FollowUpInsuranceClaims(deps)))

    // ── MANTENIMIENTO ──────────────────────────────────────────────
    scheduler.AddFunc("0 3 * * *",  withLock("clean-tokens",    jobs.CleanExpiredTokens(deps)))
    scheduler.AddFunc("0 4 * * *",  withLock("clean-notifs",    jobs.CleanOldNotifications(deps)))
    scheduler.AddFunc("0 2 * * 0",  withLock("db-vacuum",       jobs.DatabaseMaintenance(deps)))
    scheduler.AddFunc("0 * * * *",  withLock("occupancy-metrics", jobs.UpdateOccupancyMetrics(deps)))

    // ── SUSCRIPCIONES SaaS ─────────────────────────────────────────
    scheduler.AddFunc("0 8 * * *", withLock("subscriptions", jobs.ProcessSubscriptionRenewals(deps)))
}
```

---

## 15. ESQUEMA DE BASE DE DATOS

### 15.1 Extensiones y Tipos Base

```sql
-- Extensiones requeridas
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";
CREATE EXTENSION IF NOT EXISTS "pg_trgm";
CREATE EXTENSION IF NOT EXISTS "unaccent";
CREATE EXTENSION IF NOT EXISTS "vector";

-- Trigger reutilizable para updated_at
CREATE OR REPLACE FUNCTION fn_set_updated_at()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN NEW.updated_at = NOW(); RETURN NEW; END; $$;

-- ENUMs principales
CREATE TYPE clinic_plan            AS ENUM ('FREE','STARTER','PRO','ENTERPRISE');
CREATE TYPE clinic_status          AS ENUM ('ACTIVE','SUSPENDED','CANCELLED','PENDING_SETUP');
CREATE TYPE user_role              AS ENUM ('SUPERADMIN','OWNER','ADMIN','DENTIST','ASSISTANT','RECEPTIONIST','PATIENT');
CREATE TYPE patient_status         AS ENUM ('ACTIVE','INACTIVE','PROSPECT','BLACKLISTED','ARCHIVED');
CREATE TYPE appointment_status     AS ENUM ('SCHEDULED','CONFIRMED','CHECKED_IN','IN_PROGRESS','COMPLETED','CANCELLED','NO_SHOW','RESCHEDULED');
CREATE TYPE booking_source         AS ENUM ('RECEPTIONIST','ONLINE','AI_AGENT','PHONE','WHATSAPP','WALK_IN','REFERRAL');
CREATE TYPE invoice_status         AS ENUM ('DRAFT','ISSUED','PARTIAL','PAID','OVERDUE','CANCELLED','VOID');
CREATE TYPE payment_method         AS ENUM ('CASH','CREDIT_CARD','DEBIT_CARD','BANK_TRANSFER','NEQUI','DAVIPLATA','WOMPI','STRIPE','INSURANCE','OTHER');
CREATE TYPE stock_movement_type    AS ENUM ('PURCHASE_IN','TREATMENT_OUT','ADJUSTMENT','TRANSFER_IN','TRANSFER_OUT','EXPIRY_WRITE_OFF');
CREATE TYPE purchase_order_status  AS ENUM ('DRAFT','PENDING_APPROVAL','APPROVED','SENT','PARTIALLY_RECEIVED','FULLY_RECEIVED','CANCELLED');
CREATE TYPE notification_channel   AS ENUM ('EMAIL','SMS','WHATSAPP','PUSH','IN_APP','VOICE');
CREATE TYPE agent_task_status      AS ENUM ('PENDING','QUEUED','RUNNING','WAITING_HUMAN','COMPLETED','FAILED','CANCELLED');
CREATE TYPE outbox_status          AS ENUM ('PENDING','PROCESSING','PUBLISHED','FAILED','DEAD_LETTER');
```

### 15.2 Módulo: Clínica (Tenant Root)

```sql
CREATE TABLE clinics (
    id                      UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    slug                    VARCHAR(100) NOT NULL UNIQUE,
    name                    VARCHAR(255) NOT NULL,
    legal_name              VARCHAR(255),
    tax_id                  VARCHAR(50),                          -- NIT / RUT
    country_code            CHAR(2)      NOT NULL DEFAULT 'CO',
    timezone                VARCHAR(50)  NOT NULL DEFAULT 'America/Bogota',
    locale                  VARCHAR(10)  NOT NULL DEFAULT 'es-CO',
    currency                CHAR(3)      NOT NULL DEFAULT 'COP',
    plan                    clinic_plan  NOT NULL DEFAULT 'FREE',
    plan_expires_at         TIMESTAMPTZ,
    stripe_customer_id      VARCHAR(100),
    stripe_subscription_id  VARCHAR(100),
    status                  clinic_status NOT NULL DEFAULT 'PENDING_SETUP',
    settings                JSONB        NOT NULL DEFAULT '{}',   -- política cancelación, comisiones
    logo_url                TEXT,
    primary_color           CHAR(7),
    onboarding_completed    BOOLEAN      NOT NULL DEFAULT FALSE,
    trial_ends_at           TIMESTAMPTZ,
    max_dentists            SMALLINT     NOT NULL DEFAULT 1,
    max_patients_month      INT,
    created_at              TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at              TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    deleted_at              TIMESTAMPTZ
);
CREATE INDEX idx_clinics_status ON clinics(status) WHERE deleted_at IS NULL;

CREATE TABLE branches (
    id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id    UUID        NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    name         VARCHAR(255) NOT NULL,
    address      TEXT        NOT NULL,
    city         VARCHAR(100) NOT NULL,
    phone        VARCHAR(20),
    email        VARCHAR(255),
    is_main      BOOLEAN     NOT NULL DEFAULT FALSE,
    is_active    BOOLEAN     NOT NULL DEFAULT TRUE,
    settings     JSONB       NOT NULL DEFAULT '{}',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at   TIMESTAMPTZ
);
CREATE INDEX idx_branches_clinic ON branches(clinic_id) WHERE deleted_at IS NULL;

CREATE TABLE chairs (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id   UUID        NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    branch_id   UUID        NOT NULL REFERENCES branches(id),
    name        VARCHAR(100) NOT NULL,
    specialties TEXT[],
    equipment   JSONB       NOT NULL DEFAULT '{}',
    is_active   BOOLEAN     NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE users (
    id                    UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id             UUID        NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    branch_id             UUID        REFERENCES branches(id),
    email                 VARCHAR(255) NOT NULL,
    phone                 VARCHAR(20),
    password_hash         TEXT        NOT NULL,
    first_name            VARCHAR(100) NOT NULL,
    last_name             VARCHAR(100) NOT NULL,
    role                  user_role   NOT NULL DEFAULT 'RECEPTIONIST',
    license_number        VARCHAR(100),                           -- odontólogos
    specialties           TEXT[],
    commission_rate       DECIMAL(5,2) DEFAULT 0,
    color_calendar        CHAR(7),
    totp_secret           TEXT,
    totp_enabled          BOOLEAN     NOT NULL DEFAULT FALSE,
    failed_login_attempts SMALLINT    NOT NULL DEFAULT 0,
    locked_until          TIMESTAMPTZ,
    status                VARCHAR(20) NOT NULL DEFAULT 'PENDING_VERIFICATION',
    email_verified        BOOLEAN     NOT NULL DEFAULT FALSE,
    last_login_at         TIMESTAMPTZ,
    avatar_url            TEXT,
    preferences           JSONB       NOT NULL DEFAULT '{}',
    reset_token           TEXT,
    reset_token_expires_at TIMESTAMPTZ,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at            TIMESTAMPTZ,
    UNIQUE(email, clinic_id)
);
CREATE INDEX idx_users_clinic ON users(clinic_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_users_email  ON users(email)     WHERE deleted_at IS NULL;

CREATE TABLE work_schedules (
    id                    UUID      PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id             UUID      NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    user_id               UUID      NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    branch_id             UUID      NOT NULL REFERENCES branches(id),
    day_of_week           SMALLINT  NOT NULL CHECK (day_of_week BETWEEN 0 AND 6),
    start_time            TIME      NOT NULL,
    end_time              TIME      NOT NULL,
    break_start           TIME,
    break_end             TIME,
    slot_duration_minutes SMALLINT  NOT NULL DEFAULT 30,
    is_active             BOOLEAN   NOT NULL DEFAULT TRUE,
    valid_from            DATE,
    valid_until           DATE,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_schedule_hours CHECK (end_time > start_time)
);

CREATE TABLE treatment_catalog (
    id                UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id         UUID         NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    code              VARCHAR(50),
    name              VARCHAR(255) NOT NULL,
    description       TEXT,
    category          VARCHAR(100),
    default_price     DECIMAL(12,2) NOT NULL DEFAULT 0,
    duration_minutes  SMALLINT     NOT NULL DEFAULT 30,
    requires_lab      BOOLEAN      NOT NULL DEFAULT FALSE,
    consumables       JSONB        NOT NULL DEFAULT '[]',        -- [{product_id, qty}]
    is_active         BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at        TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
```

### 15.3 Módulo: Pacientes

```sql
CREATE TABLE patients (
    id                   UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id            UUID          NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    external_id          VARCHAR(100),
    document_type        VARCHAR(20),
    document_number      VARCHAR(50),
    first_name           VARCHAR(100)  NOT NULL,
    last_name            VARCHAR(100)  NOT NULL,
    date_of_birth        DATE,
    gender               VARCHAR(20),
    email                VARCHAR(255),
    phone                VARCHAR(20)   NOT NULL,
    phone_secondary      VARCHAR(20),
    address              TEXT,
    city                 VARCHAR(100),
    country_code         CHAR(2)       NOT NULL DEFAULT 'CO',
    emergency_contact    JSONB,                                  -- {name, phone, relationship}
    allergies            TEXT[],
    current_medications  TEXT[],
    medical_conditions   TEXT[],
    blood_type           VARCHAR(5),
    medical_notes        TEXT,
    insurance_provider   VARCHAR(255),
    insurance_policy_no  VARCHAR(100),
    insurance_expires_at DATE,
    insurance_coverage   JSONB,
    acquisition_source   VARCHAR(100),
    referred_by          UUID          REFERENCES patients(id),
    -- AI Scoring
    lifetime_value       DECIMAL(12,2) NOT NULL DEFAULT 0,
    churn_risk_score     DECIMAL(5,4)  NOT NULL DEFAULT 0 CHECK (churn_risk_score BETWEEN 0 AND 1),
    pltv_score           DECIMAL(12,2) NOT NULL DEFAULT 0,
    no_show_count        SMALLINT      NOT NULL DEFAULT 0,
    cancellation_count   SMALLINT      NOT NULL DEFAULT 0,
    last_visit_at        TIMESTAMPTZ,
    next_visit_at        TIMESTAMPTZ,
    status               patient_status NOT NULL DEFAULT 'ACTIVE',
    tags                 TEXT[],
    notes                TEXT,
    -- Consentimientos
    consent_data_at      TIMESTAMPTZ,
    consent_marketing    BOOLEAN       NOT NULL DEFAULT FALSE,
    consent_clinical     BOOLEAN       NOT NULL DEFAULT FALSE,
    -- Portal paciente
    portal_enabled       BOOLEAN       NOT NULL DEFAULT FALSE,
    portal_password_hash TEXT,
    portal_last_login_at TIMESTAMPTZ,
    -- Referidos
    referral_code        VARCHAR(20)   UNIQUE,
    created_by           UUID          REFERENCES users(id),
    created_at           TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at           TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    deleted_at           TIMESTAMPTZ
);
CREATE INDEX idx_patients_clinic     ON patients(clinic_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_patients_phone      ON patients(clinic_id, phone) WHERE deleted_at IS NULL;
CREATE INDEX idx_patients_doc        ON patients(clinic_id, document_number) WHERE deleted_at IS NULL AND document_number IS NOT NULL;
CREATE INDEX idx_patients_status     ON patients(clinic_id, status) WHERE deleted_at IS NULL;
CREATE INDEX idx_patients_last_visit ON patients(clinic_id, last_visit_at) WHERE deleted_at IS NULL;
CREATE INDEX idx_patients_fts        ON patients USING GIN(
    to_tsvector('spanish', coalesce(first_name,'') || ' ' || coalesce(last_name,''))
);
CREATE INDEX idx_patients_trgm       ON patients USING GIN(
    (first_name || ' ' || last_name) gin_trgm_ops
);
```

### 15.4 Módulo: Citas

```sql
CREATE TABLE appointments (
    id                       UUID               PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id                UUID               NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    branch_id                UUID               NOT NULL REFERENCES branches(id),
    patient_id               UUID               NOT NULL REFERENCES patients(id),
    dentist_id               UUID               NOT NULL REFERENCES users(id),
    chair_id                 UUID               REFERENCES chairs(id),
    treatment_ids            UUID[]             NOT NULL DEFAULT '{}',
    status                   appointment_status NOT NULL DEFAULT 'SCHEDULED',
    scheduled_at             TIMESTAMPTZ        NOT NULL,
    duration_minutes         SMALLINT           NOT NULL DEFAULT 30 CHECK (duration_minutes > 0),
    ends_at                  TIMESTAMPTZ        NOT NULL,
    source                   booking_source     NOT NULL DEFAULT 'RECEPTIONIST',
    notes                    TEXT,
    internal_notes           TEXT,
    chief_complaint          TEXT,
    check_in_at              TIMESTAMPTZ,
    started_at               TIMESTAMPTZ,
    completed_at             TIMESTAMPTZ,
    cancellation_reason      TEXT,
    cancelled_by             UUID               REFERENCES users(id),
    cancelled_at             TIMESTAMPTZ,
    no_show_penalty          DECIMAL(10,2),
    no_show_penalty_invoiced BOOLEAN            NOT NULL DEFAULT FALSE,
    reminder_72h_sent_at     TIMESTAMPTZ,
    reminder_24h_sent_at     TIMESTAMPTZ,
    reminder_2h_sent_at      TIMESTAMPTZ,
    confirmed_at             TIMESTAMPTZ,
    nps_sent_at              TIMESTAMPTZ,
    nps_score                SMALLINT           CHECK (nps_score BETWEEN 0 AND 10),
    nps_comment              TEXT,
    is_emergency             BOOLEAN            NOT NULL DEFAULT FALSE,
    is_first_visit           BOOLEAN            NOT NULL DEFAULT FALSE,
    is_recurring             BOOLEAN            NOT NULL DEFAULT FALSE,
    recurring_parent_id      UUID               REFERENCES appointments(id),
    checkin_token            VARCHAR(64)        UNIQUE,
    checkin_token_expires_at TIMESTAMPTZ,
    agent_task_id            UUID,                                -- FK → agent_tasks (definida más adelante)
    metadata                 JSONB              NOT NULL DEFAULT '{}',
    created_by               UUID               REFERENCES users(id),
    created_at               TIMESTAMPTZ        NOT NULL DEFAULT NOW(),
    updated_at               TIMESTAMPTZ        NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_appointment_times CHECK (ends_at > scheduled_at)
);
CREATE INDEX idx_appt_clinic       ON appointments(clinic_id);
CREATE INDEX idx_appt_patient      ON appointments(patient_id);
CREATE INDEX idx_appt_dentist_date ON appointments(dentist_id, scheduled_at);
CREATE INDEX idx_appt_branch_date  ON appointments(branch_id, scheduled_at);
CREATE INDEX idx_appt_status       ON appointments(clinic_id, status);
CREATE INDEX idx_appt_reminders    ON appointments(clinic_id, scheduled_at)
    WHERE status IN ('SCHEDULED','CONFIRMED') AND reminder_24h_sent_at IS NULL;

CREATE TABLE waitlist_entries (
    id              UUID      PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID      NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    branch_id       UUID      NOT NULL REFERENCES branches(id),
    patient_id      UUID      NOT NULL REFERENCES patients(id),
    dentist_id      UUID      REFERENCES users(id),
    treatment_id    UUID      REFERENCES treatment_catalog(id),
    preferred_dates DATERANGE,
    preferred_times JSONB,
    priority        SMALLINT  NOT NULL DEFAULT 5,
    notes           TEXT,
    notified_at     TIMESTAMPTZ,
    booked_at       TIMESTAMPTZ,
    status          VARCHAR(20) NOT NULL DEFAULT 'WAITING',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

### 15.5 Módulo: Historia Clínica

```sql
CREATE TABLE clinical_records (
    id              UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID    NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    patient_id      UUID    NOT NULL REFERENCES patients(id),
    appointment_id  UUID    REFERENCES appointments(id),
    dentist_id      UUID    NOT NULL REFERENCES users(id),
    chief_complaint TEXT,
    clinical_notes  TEXT,
    diagnosis_codes TEXT[],                                      -- CIE-10
    vitals          JSONB,                                       -- {bp, pulse, temp, weight, height}
    odontogram      JSONB   NOT NULL DEFAULT '{}',               -- estado por pieza dental
    is_signed       BOOLEAN NOT NULL DEFAULT FALSE,
    signed_at       TIMESTAMPTZ,
    signed_by       UUID    REFERENCES users(id),
    signed_hash     TEXT,                                        -- SHA-256 del contenido
    ai_insights     JSONB,
    ai_summary      TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
    -- REGLA: append-only — solo se agregan evoluciones, NO se modifica contenido firmado
);
CREATE INDEX idx_clinical_records_patient ON clinical_records(patient_id);
CREATE INDEX idx_clinical_records_clinic  ON clinical_records(clinic_id);

CREATE TABLE clinical_record_evolutions (   -- append-only, sin updated_at
    id                  UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id           UUID    NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    clinical_record_id  UUID    NOT NULL REFERENCES clinical_records(id),
    dentist_id          UUID    NOT NULL REFERENCES users(id),
    notes               TEXT    NOT NULL,
    odontogram_delta    JSONB,                                   -- cambios incrementales
    vitals              JSONB,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE treatment_plans (
    id                 UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id          UUID    NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    patient_id         UUID    NOT NULL REFERENCES patients(id),
    clinical_record_id UUID    REFERENCES clinical_records(id),
    dentist_id         UUID    NOT NULL REFERENCES users(id),
    title              VARCHAR(255) NOT NULL,
    total_estimated    DECIMAL(12,2) NOT NULL DEFAULT 0,
    total_completed    DECIMAL(12,2) NOT NULL DEFAULT 0,
    status             VARCHAR(20) NOT NULL DEFAULT 'DRAFT',    -- DRAFT|ACTIVE|COMPLETED|CANCELLED
    approved_at        TIMESTAMPTZ,
    completed_at       TIMESTAMPTZ,
    notes              TEXT,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE prescriptions (
    id                 UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id          UUID    NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    clinical_record_id UUID    NOT NULL REFERENCES clinical_records(id),
    dentist_id         UUID    NOT NULL REFERENCES users(id),
    patient_id         UUID    NOT NULL REFERENCES patients(id),
    drug_name          VARCHAR(255) NOT NULL,
    dosage             VARCHAR(100) NOT NULL,
    frequency          VARCHAR(100) NOT NULL,
    duration           VARCHAR(100),
    instructions       TEXT,
    is_controlled      BOOLEAN NOT NULL DEFAULT FALSE,
    allergy_checked    BOOLEAN NOT NULL DEFAULT FALSE,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE clinical_attachments (
    id                 UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id          UUID    NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    clinical_record_id UUID    NOT NULL REFERENCES clinical_records(id),
    appointment_id     UUID    REFERENCES appointments(id),
    dentist_id         UUID    NOT NULL REFERENCES users(id),
    file_type          VARCHAR(50) NOT NULL,                     -- XRAY|PHOTO|DOCUMENT
    mime_type          VARCHAR(100) NOT NULL,
    file_name          VARCHAR(255) NOT NULL,
    storage_key        TEXT    NOT NULL,                         -- MinIO/S3 key
    file_size_bytes    BIGINT,
    tooth_number       SMALLINT,
    notes              TEXT,
    ai_analysis        JSONB,                                    -- resultado DiagnosticAgent
    is_encrypted       BOOLEAN NOT NULL DEFAULT TRUE,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_clinical_attachments_record ON clinical_attachments(clinical_record_id);

-- Embeddings para búsqueda semántica (pgvector)
CREATE TABLE clinical_embeddings (
    id                 UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id          UUID    NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    clinical_record_id UUID    NOT NULL REFERENCES clinical_records(id) ON DELETE CASCADE,
    patient_id         UUID    NOT NULL REFERENCES patients(id),
    embedding          vector(1536),                             -- text-embedding-3-large
    content_hash       VARCHAR(64),
    model_version      VARCHAR(50),
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_clinical_embeddings_vec ON clinical_embeddings
    USING ivfflat(embedding vector_cosine_ops);
```

### 15.6 Módulo: Facturación

```sql
CREATE TABLE invoices (
    id                      UUID           PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id               UUID           NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    patient_id              UUID           NOT NULL REFERENCES patients(id),
    appointment_id          UUID           REFERENCES appointments(id),
    treatment_plan_id       UUID           REFERENCES treatment_plans(id),
    number                  VARCHAR(50)    NOT NULL,
    status                  invoice_status NOT NULL DEFAULT 'DRAFT',
    subtotal                DECIMAL(12,2)  NOT NULL DEFAULT 0,
    discount_total          DECIMAL(12,2)  NOT NULL DEFAULT 0,
    tax_total               DECIMAL(12,2)  NOT NULL DEFAULT 0,
    total                   DECIMAL(12,2)  NOT NULL DEFAULT 0,
    paid_amount             DECIMAL(12,2)  NOT NULL DEFAULT 0,
    balance_due             DECIMAL(12,2)  GENERATED ALWAYS AS (total - paid_amount) STORED,
    currency                CHAR(3)        NOT NULL DEFAULT 'COP',
    issued_at               TIMESTAMPTZ,
    due_date                DATE           NOT NULL,
    electronic_invoice_id   VARCHAR(100),                        -- DIAN/SAT
    electronic_cufe         VARCHAR(255),
    electronic_qr_code      TEXT,
    electronic_sent_at      TIMESTAMPTZ,
    notes                   TEXT,
    collection_attempts     SMALLINT       NOT NULL DEFAULT 0,
    last_collection_attempt TIMESTAMPTZ,
    metadata                JSONB          NOT NULL DEFAULT '{}',
    created_by              UUID           REFERENCES users(id),
    created_at              TIMESTAMPTZ    NOT NULL DEFAULT NOW(),
    updated_at              TIMESTAMPTZ    NOT NULL DEFAULT NOW(),
    UNIQUE(clinic_id, number)
);
CREATE INDEX idx_invoices_status  ON invoices(clinic_id, status);
CREATE INDEX idx_invoices_due     ON invoices(clinic_id, due_date)
    WHERE status NOT IN ('PAID','CANCELLED','VOID');
CREATE INDEX idx_invoices_overdue ON invoices(clinic_id, due_date, balance_due)
    WHERE status = 'OVERDUE';

CREATE TABLE payments (
    id                  UUID           PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id           UUID           NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    invoice_id          UUID           NOT NULL REFERENCES invoices(id),
    patient_id          UUID           NOT NULL REFERENCES patients(id),
    amount              DECIMAL(12,2)  NOT NULL CHECK (amount > 0),
    currency            CHAR(3)        NOT NULL DEFAULT 'COP',
    method              payment_method NOT NULL,
    status              VARCHAR(20)    NOT NULL DEFAULT 'PENDING',
    psp_provider        VARCHAR(50),                             -- STRIPE|WOMPI|MANUAL
    psp_transaction_id  VARCHAR(255),
    psp_response        JSONB,
    authorization_code  VARCHAR(100),
    receipt_url         TEXT,
    installment_id      UUID,                                    -- FK a payment_plan_installments
    processed_at        TIMESTAMPTZ,
    failed_at           TIMESTAMPTZ,
    refunded_at         TIMESTAMPTZ,
    refunded_amount     DECIMAL(12,2)  NOT NULL DEFAULT 0,
    refund_reason       TEXT,
    received_by         UUID           REFERENCES users(id),
    created_at          TIMESTAMPTZ    NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ    NOT NULL DEFAULT NOW()
);

CREATE TABLE payment_plans (
    id                  UUID     PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id           UUID     NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    invoice_id          UUID     NOT NULL REFERENCES invoices(id),
    patient_id          UUID     NOT NULL REFERENCES patients(id),
    total_amount        DECIMAL(12,2) NOT NULL,
    installments        SMALLINT NOT NULL CHECK (installments > 1),
    installment_amount  DECIMAL(12,2) NOT NULL,
    frequency           VARCHAR(20) NOT NULL DEFAULT 'MONTHLY',  -- WEEKLY|BIWEEKLY|MONTHLY
    first_due_date      DATE     NOT NULL,
    auto_charge         BOOLEAN  NOT NULL DEFAULT FALSE,
    payment_token       TEXT,                                    -- token de tarjeta
    status              VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
    completed_at        TIMESTAMPTZ,
    cancelled_at        TIMESTAMPTZ,
    notes               TEXT,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE insurance_claims (
    id               UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id        UUID    NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    invoice_id       UUID    NOT NULL REFERENCES invoices(id),
    patient_id       UUID    NOT NULL REFERENCES patients(id),
    provider_name    VARCHAR(255) NOT NULL,
    policy_number    VARCHAR(100) NOT NULL,
    claimed_amount   DECIMAL(12,2) NOT NULL,
    approved_amount  DECIMAL(12,2),
    status           VARCHAR(30) NOT NULL DEFAULT 'DRAFT',       -- DRAFT|SUBMITTED|APPROVED|REJECTED|PAID
    submitted_at     TIMESTAMPTZ,
    response_at      TIMESTAMPTZ,
    paid_at          TIMESTAMPTZ,
    rejection_reason TEXT,
    documents        JSONB NOT NULL DEFAULT '[]',
    notes            TEXT,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE collection_activities (
    id            UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id     UUID    NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    invoice_id    UUID    NOT NULL REFERENCES invoices(id),
    patient_id    UUID    NOT NULL REFERENCES patients(id),
    type          VARCHAR(30) NOT NULL,                          -- EMAIL|SMS|WHATSAPP|CALL|AI_OUTREACH
    channel       notification_channel,
    subject       VARCHAR(255),
    body          TEXT,
    status        VARCHAR(20) NOT NULL DEFAULT 'QUEUED',
    ai_generated  BOOLEAN     NOT NULL DEFAULT FALSE,
    performed_by  UUID        REFERENCES users(id),              -- NULL = AI Agent
    performed_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    response      TEXT,
    response_at   TIMESTAMPTZ,
    external_id   VARCHAR(255),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

### 15.7 Módulo: Inventario

```sql
CREATE TABLE suppliers (
    id              UUID     PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID     NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    name            VARCHAR(255) NOT NULL,
    tax_id          VARCHAR(50),
    contact_name    VARCHAR(255),
    email           VARCHAR(255),
    phone           VARCHAR(20),
    payment_terms   VARCHAR(100),
    lead_time_days  SMALLINT NOT NULL DEFAULT 7,
    rating          DECIMAL(3,2),
    notes           TEXT,
    is_active       BOOLEAN  NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at      TIMESTAMPTZ
);

CREATE TABLE products (
    id                UUID     PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id         UUID     NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    supplier_id       UUID     REFERENCES suppliers(id),
    sku               VARCHAR(100),
    barcode           VARCHAR(100),
    name              VARCHAR(255) NOT NULL,
    category          VARCHAR(100),
    unit_of_measure   VARCHAR(30) NOT NULL DEFAULT 'UNIT',
    unit_cost         DECIMAL(12,2) NOT NULL DEFAULT 0,
    min_stock         DECIMAL(12,3) NOT NULL DEFAULT 0,
    max_stock         DECIMAL(12,3),
    reorder_point     DECIMAL(12,3) NOT NULL DEFAULT 0,
    reorder_qty       DECIMAL(12,3),
    requires_lot      BOOLEAN  NOT NULL DEFAULT FALSE,
    requires_expiry   BOOLEAN  NOT NULL DEFAULT FALSE,
    is_critical       BOOLEAN  NOT NULL DEFAULT FALSE,           -- stockout detiene tratamientos
    is_active         BOOLEAN  NOT NULL DEFAULT TRUE,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at        TIMESTAMPTZ,
    UNIQUE(clinic_id, sku)
);
CREATE INDEX idx_products_clinic  ON products(clinic_id) WHERE deleted_at IS NULL AND is_active;
CREATE INDEX idx_products_barcode ON products(clinic_id, barcode) WHERE barcode IS NOT NULL;

CREATE TABLE stock_levels (
    id            UUID     PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id     UUID     NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    product_id    UUID     NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    location_id   UUID     NOT NULL,                            -- FK → stock_locations
    quantity      DECIMAL(12,3) NOT NULL DEFAULT 0,
    reserved_qty  DECIMAL(12,3) NOT NULL DEFAULT 0,
    available_qty DECIMAL(12,3) GENERATED ALWAYS AS (quantity - reserved_qty) STORED,
    updated_at    TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    UNIQUE(product_id, location_id)
);

CREATE TABLE stock_movements (
    id                UUID                PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id         UUID                NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    product_id        UUID                NOT NULL REFERENCES products(id),
    location_id       UUID                NOT NULL,
    movement_type     stock_movement_type NOT NULL,
    quantity          DECIMAL(12,3)       NOT NULL,             -- positivo=entrada, negativo=salida
    unit_cost         DECIMAL(12,2)       NOT NULL DEFAULT 0,
    lot_number        VARCHAR(100),
    expiry_date       DATE,
    reference_type    VARCHAR(50),                              -- APPOINTMENT|PURCHASE_ORDER|ADJUSTMENT
    reference_id      UUID,
    appointment_id    UUID                REFERENCES appointments(id),
    purchase_order_id UUID,                                     -- FK definida más adelante
    performed_by      UUID                REFERENCES users(id),
    notes             TEXT,
    created_at        TIMESTAMPTZ         NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_stock_movements_product ON stock_movements(product_id);
CREATE INDEX idx_stock_movements_date    ON stock_movements(clinic_id, created_at);

CREATE TABLE purchase_orders (
    id               UUID                   PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id        UUID                   NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    branch_id        UUID                   NOT NULL REFERENCES branches(id),
    supplier_id      UUID                   NOT NULL REFERENCES suppliers(id),
    po_number        VARCHAR(50)            NOT NULL,
    status           purchase_order_status  NOT NULL DEFAULT 'DRAFT',
    subtotal         DECIMAL(12,2)          NOT NULL DEFAULT 0,
    total            DECIMAL(12,2)          NOT NULL DEFAULT 0,
    currency         CHAR(3)                NOT NULL DEFAULT 'COP',
    expected_date    DATE,
    received_date    DATE,
    ai_generated     BOOLEAN                NOT NULL DEFAULT FALSE,
    notes            TEXT,
    approved_by      UUID                   REFERENCES users(id),
    approved_at      TIMESTAMPTZ,
    rejection_reason TEXT,
    created_by       UUID                   REFERENCES users(id),
    created_at       TIMESTAMPTZ            NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ            NOT NULL DEFAULT NOW(),
    UNIQUE(clinic_id, po_number)
);
ALTER TABLE stock_movements ADD CONSTRAINT fk_stock_movements_po
    FOREIGN KEY (purchase_order_id) REFERENCES purchase_orders(id);
```

### 15.8 Módulo: Agentes (AaaS)

```sql
-- ── AGENT_TASKS — toda tarea de agente ────────────────────────────
CREATE TABLE agent_tasks (
    id              UUID      PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID      NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    agent_name      VARCHAR(50) NOT NULL,                       -- scheduler|collector|inventory|diagnostic|marketing|analytics
    task_type       VARCHAR(100) NOT NULL,
    status          agent_task_status NOT NULL DEFAULT 'PENDING',
    priority        VARCHAR(20) NOT NULL DEFAULT 'NORMAL',      -- LOW|NORMAL|HIGH|CRITICAL
    input           JSONB     NOT NULL,
    output          JSONB,
    execution_plan  JSONB,                                      -- acciones planificadas
    actions         JSONB     NOT NULL DEFAULT '[]',            -- AgentAction[] ejecutados
    reflections     JSONB     NOT NULL DEFAULT '[]',
    escalation_info JSONB,                                      -- EscalationInfo si aplica
    retry_count     INT       NOT NULL DEFAULT 0,
    max_retries     INT       NOT NULL DEFAULT 3,
    tokens_used     INT       NOT NULL DEFAULT 0,
    cost_usd        DECIMAL(10,6),
    correlation_id  VARCHAR(100),                               -- vincula con evento de dominio
    scheduled_at    TIMESTAMPTZ,
    started_at      TIMESTAMPTZ,
    completed_at    TIMESTAMPTZ,
    deadline        TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_agent_tasks_clinic_agent ON agent_tasks(clinic_id, agent_name);
CREATE INDEX idx_agent_tasks_status       ON agent_tasks(status, scheduled_at)
    WHERE status IN ('PENDING','QUEUED');
CREATE INDEX idx_agent_tasks_correlation  ON agent_tasks(correlation_id)
    WHERE correlation_id IS NOT NULL;

-- ── AGENT_MEMORY — memoria persistente por agente + sujeto ────────
CREATE TABLE agent_memory (
    id           UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id    UUID    NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    agent_name   VARCHAR(50) NOT NULL,
    subject_id   VARCHAR(100) NOT NULL,                         -- patient_id, clinic_id, etc.
    subject_type VARCHAR(50)  NOT NULL,                         -- patient|clinic|invoice
    short_term   JSONB   NOT NULL DEFAULT '{}',                 -- sesión actual
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(clinic_id, agent_name, subject_id, subject_type)
);

CREATE TABLE agent_memory_entries (
    id         UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    memory_id  UUID    NOT NULL REFERENCES agent_memory(id) ON DELETE CASCADE,
    content    TEXT    NOT NULL,
    embedding  vector(1536),                                    -- pgvector long-term memory
    metadata   JSONB   NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_agent_memory_embedding ON agent_memory_entries
    USING ivfflat (embedding vector_cosine_ops) WITH (lists = 100);

-- ── BOOKING_SESSIONS — SchedulerAgent ─────────────────────────────
CREATE TABLE booking_sessions (
    id               UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id        UUID    NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    agent_task_id    UUID    NOT NULL REFERENCES agent_tasks(id),
    patient_phone    VARCHAR(20) NOT NULL,
    patient_id       UUID    REFERENCES patients(id),
    channel          VARCHAR(20) NOT NULL,                      -- WHATSAPP|SMS|WEB_WIDGET
    conversation_log JSONB   NOT NULL DEFAULT '[]',             -- [{role, content, tool_calls, timestamp}]
    intent_detected  VARCHAR(50),                               -- BOOK|CANCEL|RESCHEDULE|INFO|EMERGENCY
    proposed_slots   JSONB,
    selected_slot    JSONB,
    appointment_id   UUID    REFERENCES appointments(id),
    status           VARCHAR(30) NOT NULL DEFAULT 'ACTIVE',     -- ACTIVE|CONFIRMED|CANCELLED|ESCALATED|EXPIRED
    escalated_at     TIMESTAMPTZ,
    expires_at       TIMESTAMPTZ NOT NULL,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_booking_sessions_phone ON booking_sessions(clinic_id, patient_phone)
    WHERE status = 'ACTIVE';

-- ── COLLECTION_CAMPAIGNS — CollectorAgent ─────────────────────────
CREATE TABLE collection_campaigns (
    id              UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID    NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    agent_task_id   UUID    REFERENCES agent_tasks(id),
    invoice_id      UUID    NOT NULL REFERENCES invoices(id),
    patient_id      UUID    NOT NULL REFERENCES patients(id),
    aging_days      INT     NOT NULL,
    strategy        JSONB   NOT NULL,                           -- tone, channels, max_attempts
    activities      JSONB   NOT NULL DEFAULT '[]',
    status          VARCHAR(30) NOT NULL DEFAULT 'ACTIVE',      -- ACTIVE|RESOLVED|ESCALATED|PAUSED
    payment_plan_id UUID    REFERENCES payment_plans(id),
    escalated_at    TIMESTAMPTZ,
    resolved_at     TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(clinic_id, invoice_id)
);

-- ── XRAY_ANALYSES — DiagnosticAgent ───────────────────────────────
CREATE TABLE xray_analyses (
    id               UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id        UUID    NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    agent_task_id    UUID    NOT NULL REFERENCES agent_tasks(id),
    attachment_id    UUID    NOT NULL,                          -- FK → clinical_attachments
    patient_id       UUID    NOT NULL REFERENCES patients(id),
    dentist_id       UUID    NOT NULL REFERENCES users(id),
    findings         JSONB   NOT NULL DEFAULT '[]',             -- [{tooth, finding, confidence}]
    confidence       DECIMAL(4,3),
    disclaimer       TEXT    NOT NULL,                          -- SIEMPRE presente, inmutable
    agent_version    VARCHAR(50),
    model_used       VARCHAR(100),
    validated_by     UUID    REFERENCES users(id),              -- odontólogo que validó
    validated_at     TIMESTAMPTZ,
    validation_notes TEXT,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- ── NL_QUERIES — AnalyticsAgent ────────────────────────────────────
CREATE TABLE nl_queries (
    id            UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id     UUID    NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    agent_task_id UUID    NOT NULL REFERENCES agent_tasks(id),
    user_id       UUID    NOT NULL REFERENCES users(id),
    question      TEXT    NOT NULL,
    generated_sql TEXT,                                         -- auditado
    sql_validated BOOLEAN NOT NULL DEFAULT FALSE,
    answer        TEXT,
    chart_data    JSONB,
    confidence    DECIMAL(4,3),
    tokens_used   INT,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- ── AGENT_FEATURE_FLAGS — habilitar agentes por tenant ────────────
CREATE TABLE agent_feature_flags (
    id          UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id   UUID    NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    agent_name  VARCHAR(50) NOT NULL,
    enabled     BOOLEAN NOT NULL DEFAULT FALSE,
    config      JSONB   NOT NULL DEFAULT '{}',                  -- límites autonomía, horario, tono
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(clinic_id, agent_name)
);

-- ── OUTBOX_EVENTS — Transactional Outbox Pattern ──────────────────
CREATE TABLE outbox_events (
    id              UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID,
    aggregate_type  VARCHAR(100) NOT NULL,
    aggregate_id    UUID         NOT NULL,
    event_type      VARCHAR(200) NOT NULL,
    payload         JSONB        NOT NULL,
    headers         JSONB        NOT NULL DEFAULT '{}',
    status          outbox_status NOT NULL DEFAULT 'PENDING',
    attempts        INT          NOT NULL DEFAULT 0,
    next_retry_at   TIMESTAMPTZ,
    processed_at    TIMESTAMPTZ,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_outbox_pending ON outbox_events(status, next_retry_at)
    WHERE status = 'PENDING';
```

### 15.9 Módulo: Comunicaciones y Marketing

```sql
CREATE TABLE notification_log (
    id              UUID                 PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID                 NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    patient_id      UUID                 REFERENCES patients(id),
    channel         notification_channel NOT NULL,
    direction       VARCHAR(10)          NOT NULL DEFAULT 'OUTBOUND',
    event_type      VARCHAR(100)         NOT NULL,
    subject         TEXT,
    body            TEXT                 NOT NULL,
    status          VARCHAR(20)          NOT NULL DEFAULT 'QUEUED',
    external_id     VARCHAR(255),                                -- ID del proveedor
    sent_at         TIMESTAMPTZ,
    delivered_at    TIMESTAMPTZ,
    read_at         TIMESTAMPTZ,
    failed_at       TIMESTAMPTZ,
    error_message   TEXT,
    created_at      TIMESTAMPTZ          NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_notification_log_patient ON notification_log(patient_id);
CREATE INDEX idx_notification_log_clinic  ON notification_log(clinic_id, created_at);

CREATE TABLE campaigns (
    id              UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID    NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    name            VARCHAR(255) NOT NULL,
    type            VARCHAR(30)  NOT NULL,                       -- ONE_TIME|RECURRING|TRIGGERED|AB_TEST
    status          VARCHAR(20)  NOT NULL DEFAULT 'DRAFT',
    segment_criteria JSONB       NOT NULL DEFAULT '{}',
    channels        notification_channel[] NOT NULL,
    template_a      TEXT         NOT NULL,
    template_b      TEXT,                                        -- para A/B testing
    winner_template TEXT,                                        -- resultado A/B
    scheduled_at    TIMESTAMPTZ,
    sent_count      INT          NOT NULL DEFAULT 0,
    delivered_count INT          NOT NULL DEFAULT 0,
    opened_count    INT          NOT NULL DEFAULT 0,
    converted_count INT          NOT NULL DEFAULT 0,
    ai_generated    BOOLEAN      NOT NULL DEFAULT FALSE,
    created_by      UUID         REFERENCES users(id),
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TABLE nps_responses (
    id             UUID     PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id      UUID     NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    patient_id     UUID     NOT NULL REFERENCES patients(id),
    appointment_id UUID     REFERENCES appointments(id),
    score          SMALLINT NOT NULL CHECK (score BETWEEN 0 AND 10),
    comment        TEXT,
    channel        notification_channel NOT NULL,
    responded_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_nps_clinic ON nps_responses(clinic_id, responded_at);
```

---

## 16. ESTRUCTURA DE PROYECTO GO

```
dentalos/
│
├── cmd/
│   ├── api/
│   │   ├── main.go                     # HTTP API Gateway — Composition Root
│   │   └── wire.go                     # DI wiring
│   ├── agent-runner/
│   │   ├── main.go                     # Ejecuta AgentTasks del queue
│   │   └── wire.go
│   ├── worker/
│   │   └── main.go                     # Event consumers (Watermill)
│   └── scheduler/
│       └── main.go                     # Cron jobs
│
├── internal/
│   │
│   ├── shared/                         # SHARED KERNEL
│   │   ├── domain/
│   │   │   ├── id.go                   # UUID wrappers tipados
│   │   │   ├── money.go                # Value Object Money
│   │   │   ├── pagination.go
│   │   │   └── domain_event.go
│   │   └── testhelpers/
│   │       ├── fixtures.go             # Factory functions para tests
│   │       └── assertions.go
│   │
│   ├── core/                           # CORE BOUNDED CONTEXTS
│   │   ├── clinic/
│   │   │   ├── domain/                 # clinic.go · branch.go · user.go · events.go · repository.go
│   │   │   ├── application/commands/   # create_clinic.go · onboard_clinic.go · create_user.go
│   │   │   ├── application/queries/    # get_clinic.go · list_branches.go
│   │   │   ├── application/ports/      # incoming.go · outgoing.go
│   │   │   ├── infrastructure/postgres/
│   │   │   └── interfaces/http/        # handler.go · dto.go
│   │   │
│   │   ├── patient/
│   │   │   ├── domain/                 # patient.go · personal_info.go · medical_history.go · risk_score.go
│   │   │   ├── application/commands/   # create_patient.go · update_patient.go · detect_duplicates.go
│   │   │   ├── application/queries/    # search_patients.go · get_patient.go
│   │   │   ├── infrastructure/postgres/
│   │   │   └── interfaces/http/
│   │   │
│   │   ├── appointment/
│   │   │   ├── domain/                 # appointment.go · chair.go · schedule.go · slot.go · waitlist.go
│   │   │   ├── application/commands/   # book_appointment.go · cancel_appointment.go · checkin.go · mark_no_show.go
│   │   │   ├── application/queries/    # get_available_slots.go · get_appointment.go
│   │   │   ├── infrastructure/postgres/
│   │   │   └── interfaces/
│   │   │       ├── http/               # handler.go (incl. WebSocket)
│   │   │       ├── events/             # handler.go (escucha eventos)
│   │   │       └── cron/               # reminder_jobs.go
│   │   │
│   │   ├── clinical/
│   │   │   ├── domain/                 # clinical_record.go · odontogram.go · treatment_plan.go · prescription.go
│   │   │   ├── application/commands/   # create_record.go · update_odontogram.go · sign_record.go · add_prescription.go
│   │   │   ├── infrastructure/
│   │   │   │   ├── postgres/
│   │   │   │   └── storage/            # MinIO para imágenes cifradas
│   │   │   └── interfaces/http/
│   │   │
│   │   ├── billing/
│   │   │   ├── domain/                 # invoice.go · payment.go · payment_plan.go · money.go · insurance_claim.go
│   │   │   ├── application/commands/   # generate_invoice.go · apply_payment.go · create_payment_plan.go
│   │   │   ├── infrastructure/
│   │   │   │   ├── postgres/
│   │   │   │   └── psp/                # stripe_client.go · wompi_client.go
│   │   │   └── interfaces/
│   │   │       ├── http/
│   │   │       ├── events/             # invoice_generator.go (appointment.completed)
│   │   │       └── cron/               # overdue_invoices.go · scheduled_payments.go
│   │   │
│   │   ├── inventory/
│   │   │   ├── domain/                 # product.go · stock_movement.go · purchase_order.go · supplier.go
│   │   │   ├── application/commands/   # update_stock.go · create_po.go · receive_po.go
│   │   │   └── interfaces/http/
│   │   │
│   │   └── marketing/
│   │       ├── domain/                 # campaign.go · segment.go · referral.go · nps_response.go
│   │       ├── application/commands/   # create_campaign.go · execute_campaign.go
│   │       └── interfaces/http/
│   │
│   ├── agents/                         # AGENT-AS-A-SERVICE LAYER
│   │   │
│   │   ├── shared/                     # Framework compartido de agentes
│   │   │   ├── domain/
│   │   │   │   ├── agent.go            # AgentService interface
│   │   │   │   ├── agent_task.go       # Aggregate AgentTask
│   │   │   │   ├── agent_action.go
│   │   │   │   ├── agent_memory.go
│   │   │   │   ├── tool.go             # Tool interface + ToolRegistry
│   │   │   │   ├── escalation.go       # EscalationInfo + Reasons
│   │   │   │   ├── events.go
│   │   │   │   └── repository.go
│   │   │   ├── application/
│   │   │   │   ├── orchestrator.go     # AgentOrchestrator
│   │   │   │   ├── executor.go         # AgentExecutor (ciclo ReAct)
│   │   │   │   ├── supervisor.go       # CircuitBreaker + health
│   │   │   │   └── registry.go         # AgentRegistry
│   │   │   ├── infrastructure/
│   │   │   │   ├── postgres/           # agent_task_repo.go · agent_memory_repo.go
│   │   │   │   ├── llm/                # client.go · openai_adapter.go · anthropic_adapter.go
│   │   │   │   └── vector/             # pgvector_store.go (long-term memory)
│   │   │   └── testhelpers/
│   │   │       ├── mock_llm_client.go  # Mock determinístico — TDD sin tokens reales
│   │   │       ├── mock_tool.go
│   │   │       └── agent_task_builder.go
│   │   │
│   │   ├── scheduler/                  # SCHEDULER AGENT
│   │   │   ├── domain/                 # booking_session.go · slot_preference.go · events.go
│   │   │   ├── application/commands/   # process_incoming_message.go · start_booking_session.go
│   │   │   ├── infrastructure/
│   │   │   │   ├── postgres/
│   │   │   │   ├── tools/              # get_available_slots_tool.go · book_appointment_tool.go · ...
│   │   │   │   └── llm/                # scheduler_prompt.go
│   │   │   └── interfaces/
│   │   │       ├── events/             # handler.go → communication.message.received
│   │   │       └── http/               # handler.go → Internal API de control
│   │   │
│   │   ├── collector/                  # COLLECTOR AGENT
│   │   │   ├── domain/                 # collection_campaign.go · collection_strategy.go · payment_negotiation.go
│   │   │   ├── application/commands/   # start_collection_run.go · process_reply.go · negotiate_plan.go
│   │   │   ├── infrastructure/
│   │   │   │   ├── postgres/
│   │   │   │   └── tools/              # get_overdue_invoices_tool.go · send_reminder_tool.go · ...
│   │   │   └── interfaces/
│   │   │       ├── events/             # handler.go → billing.invoice.overdue
│   │   │       └── cron/               # daily_collection_job.go
│   │   │
│   │   ├── inventory/                  # INVENTORY AGENT
│   │   │   ├── domain/                 # consumption_forecast.go · purchase_recommendation.go
│   │   │   ├── application/commands/   # run_daily_analysis.go · generate_po.go
│   │   │   ├── infrastructure/
│   │   │   │   ├── tools/              # estimate_consumption_tool.go · create_po_tool.go · ...
│   │   │   │   └── ml/                 # consumption_predictor.go
│   │   │   └── interfaces/cron/        # daily_analysis_job.go
│   │   │
│   │   ├── diagnostic/                 # DIAGNOSTIC AGENT
│   │   │   ├── domain/                 # xray_analysis.go · clinical_suggestion.go · medical_disclaimer.go
│   │   │   ├── application/commands/   # analyze_xray.go · generate_summary.go · transcribe_voice.go
│   │   │   ├── infrastructure/
│   │   │   │   ├── tools/              # analyze_xray_tool.go · check_drug_interactions_tool.go · ...
│   │   │   │   ├── rag/                # clinical_knowledge_store.go (pgvector + guías clínicas)
│   │   │   │   └── vision/             # xray_analyzer.go (OpenAI Vision)
│   │   │   └── interfaces/
│   │   │       ├── events/             # handler.go → clinical.xray_uploaded
│   │   │       └── http/               # handler.go → POST /agents/diagnostic/analyze (sync)
│   │   │
│   │   ├── marketing/                  # MARKETING AGENT
│   │   │   ├── domain/                 # retention_campaign.go · patient_segment.go · campaign_variant.go
│   │   │   ├── application/commands/   # run_segmentation.go · execute_birthday.go · evaluate_ab_test.go
│   │   │   ├── infrastructure/tools/   # get_at_risk_patients_tool.go · generate_message_tool.go · ...
│   │   │   └── interfaces/
│   │   │       ├── events/             # handler.go → patient.inactive_detected · patient.birthday
│   │   │       └── cron/               # weekly_campaign_job.go
│   │   │
│   │   └── analytics/                  # ANALYTICS AGENT
│   │       ├── domain/                 # natural_language_query.go · safe_sql.go · weekly_report.go
│   │       ├── application/commands/   # answer_nl_query.go · generate_weekly_report.go
│   │       ├── infrastructure/
│   │       │   ├── tools/              # query_metrics_tool.go · generate_forecast_tool.go · ...
│   │       │   └── text_to_sql/        # query_generator.go · query_validator.go
│   │       └── interfaces/
│   │           ├── http/               # handler.go → POST /agents/analytics/query
│   │           └── cron/               # weekly_report_job.go
│   │
│   └── platform/                       # PLATFORM SERVICES (cross-cutting)
│       ├── auth/                       # JWE · session · 2FA
│       ├── notifications/              # dispatcher.go · whatsapp/ · sms/ · email/ · push/
│       ├── observability/              # tracing.go · metrics.go · logging.go
│       └── featureflags/               # feature_flag.go · repository.go
│
├── migrations/
│   ├── 000001_create_clinics.up.sql
│   ├── ...
│   ├── 000020_create_agent_tasks.up.sql
│   ├── 000021_create_agent_memory.up.sql
│   ├── 000022_create_booking_sessions.up.sql
│   └── 000025_create_nl_queries.up.sql
│
├── config/
│   ├── config.go                       # Viper struct
│   ├── config.dev.yaml
│   ├── config.staging.yaml
│   └── config.prod.yaml
│
├── docker/
│   ├── api/Dockerfile
│   ├── agent-runner/Dockerfile         # Proceso exclusivo para ejecución de agentes
│   ├── worker/Dockerfile
│   ├── scheduler/Dockerfile
│   └── postgres/init.sql
│
├── tests/
│   ├── integration/
│   │   ├── agent/                      # Tests de integración de agentes (TestContainers)
│   │   └── core/
│   └── e2e/
│       └── booking_flow_test.go        # E2E: WhatsApp → SchedulerAgent → cita creada
│
├── docker-compose.yml
├── docker-compose.dev.yml
├── Makefile
├── go.mod
└── README.md
```

---

## 17. ESTRATEGIA DE TESTING TDD

### 17.1 Pirámide de Testing

```
               ┌──────────┐
               │   E2E    │  5%  — Flows completos con DB real
              ─┴──────────┴─
             ┌──────────────┐
             │ Integration  │  20% — Repositorios + event handlers
             │  (Containers)│        con TestContainers
            ─┴──────────────┴─
           ┌──────────────────┐
           │   Unit Tests     │  75% — Domain + Use Cases
           │  (mocks on ports)│        100% determinísticos
          ─┴──────────────────┴─
```

### 17.2 Tests de Dominio (Unit)

```go
// Regla: el domain layer se testea sin ningún mock de infra

func TestAppointment_NoShow_ShouldEmitEvent(t *testing.T) {
    appt := fixtures.NewAppointmentBuilder().
        WithStatus(StatusConfirmed).
        WithScheduledAt(time.Now().Add(-30 * time.Minute)).Build()

    err := appt.MarkNoShow()

    require.NoError(t, err)
    assert.Equal(t, StatusNoShow, appt.Status)
    assert.IsType(t, AppointmentNoShow{}, appt.DomainEvents[0])
}

func TestInvoice_BalanceDue_ShouldUpdateOnPayment(t *testing.T) {
    inv := fixtures.NewInvoiceBuilder().WithTotal(money.New(100000, "COP")).Build()
    
    err := inv.ApplyPayment(money.New(60000, "COP"))
    
    require.NoError(t, err)
    assert.Equal(t, money.New(40000, "COP"), inv.BalanceDue)
}
```

### 17.3 Tests de Agentes — Mock LLM

```go
// CRÍTICO: nunca usar el LLM real en tests — usa MockLLMClient determinístico

func TestCollectorAgent_ShouldSelectFriendlyStrategy_For3DayDebt(t *testing.T) {
    campaign := fixtures.NewCollectionCampaignBuilder().
        WithAgingDays(3).
        WithPLTV(money.New(5000000, "COP")).Build()

    assert.Equal(t, CollectionToneFriendly, campaign.Strategy.Tone)
    assert.True(t, campaign.Strategy.OfferPaymentPlan)
    assert.Equal(t, 14, campaign.Strategy.EscalateAfterDays)
}

func TestSchedulerAgent_ShouldEscalate_OnEmergencyKeyword(t *testing.T) {
    mockLLM := agenthelpers.NewMockLLMClient()
    mockLLM.OnPlan("me cayó un diente, es urgente").Return(Plan{
        ToolCalls: []ToolCall{{Name: ToolEscalateToHuman, Input: `{"reason":"EMERGENCY"}`}},
    })

    session := fixtures.NewBookingSessionBuilder().Build()
    result, err := session.ProcessMessage(ctx, "me cayó un diente, es urgente", mockLLM)

    require.NoError(t, err)
    assert.Equal(t, SessionStatusEscalated, session.Status)
    assert.Equal(t, EscalationEmergency, session.EscalationInfo.Reason)
}

func TestDiagnosticAgent_XRayAnalysis_MustAlwaysHaveDisclaimer(t *testing.T) {
    analysis := XRayAnalysis{} // sin inicializar disclaimer

    err := analysis.Validate()

    assert.ErrorIs(t, err, ErrMissingMedicalDisclaimer)
}
```

### 17.4 Tests de Integración (TestContainers)

```go
func TestSchedulerAgent_Integration_FullBookingFlow(t *testing.T) {
    if testing.Short() { t.Skip() }

    pg := testcontainers.NewPostgres(ctx, t)
    rd := testcontainers.NewRedis(ctx, t)

    // Mock del LLM — no gastar tokens en tests
    mockLLM := agenthelpers.NewMockLLMClientFromFixtures("testdata/scheduler_conversations.json")

    deps   := testhelpers.BuildIntegrationDeps(pg, rd, mockLLM)
    clinic := testhelpers.SeedClinic(ctx, deps.DB)
    patient := testhelpers.SeedPatient(ctx, deps.DB, clinic.ID)
    _ = testhelpers.SeedAvailableSlot(ctx, deps.DB, clinic.ID)

    taskID, err := deps.SchedulerAgent.Enqueue(ctx, EnqueueTaskCommand{
        ClinicID: clinic.ID,
        TaskType: "process_incoming_message",
        Input: MessageInput{Phone: patient.Phone, Message: "quiero una cita para el martes"},
    })
    require.NoError(t, err)

    task := testhelpers.WaitForTask(ctx, t, deps.TaskRepo, taskID, 10*time.Second)

    assert.Equal(t, StatusCompleted, task.Status)
    appointments, _ := deps.AppointmentRepo.FindByPatientID(ctx, patient.ID)
    assert.NotEmpty(t, appointments)
}
```

### 17.5 Cobertura Requerida (CI enforcement)

```
Domain Layer (core + agents/shared):  ≥ 90%
Application Layer (use cases):        ≥ 85%
Agent Domain (por agente):            ≥ 85%
Infrastructure Layer:                 ≥ 60%
Interfaces Layer (handlers):          ≥ 70%

REGLA CI: PR no puede mergear si la cobertura baja del umbral definido.
```

---

## 18. PROCESOS DE NEGOCIO DETALLADOS

### PB-001: Ciclo Completo de Atención (End-to-End)

```
ACTORES: Paciente · Recepcionista · Odontólogo · Sistema · Agentes

────────────────────────────────────────────────────────────────────
FASE 1: SOLICITUD DE CITA
────────────────────────────────────────────────────────────────────
[Paciente] → Envía WhatsApp / contacta por teléfono / llega presencial

SI canal digital (WhatsApp/SMS/Web):
  [dental.platform.communication.message_received]
  [AgentOrchestrator] → Encola task en SchedulerAgent
  [SchedulerAgent] → Crea BookingSession
    → Identifica paciente (por teléfono) o crea nuevo
    → Consulta intención del mensaje (BOOK/CANCEL/RESCHEDULE/INFO)
    → Consulta GetAvailableSlots
    → Propone 3 opciones de horario
    → Paciente selecciona → BookAppointment tool → cita creada
    → SendConfirmation → WhatsApp con detalles
    → BookingSession.status = CONFIRMED

SI canal presencial/telefónico:
  [Recepcionista] → Busca o crea paciente en sistema
  [Recepcionista] → Selecciona slot en agenda visual
  [Sistema] → Crea cita (status: SCHEDULED)

[Sistema] emite: dental.core.appointment.scheduled

────────────────────────────────────────────────────────────────────
FASE 2: SECUENCIA DE RECORDATORIOS (automática)
────────────────────────────────────────────────────────────────────
T−72h: Recordatorio inicial (WhatsApp/Email)
T−24h: Confirmación requerida (botones: Confirmar / Cancelar / Reagendar)
  → SI confirma: status = CONFIRMED
  → SI cancela:  status = CANCELLED → activa lista de espera
  → SI reagenda: SchedulerAgent gestiona el cambio
  → SI no responde:
T−2h:  Recordatorio SMS
T−4h sin confirmar: Llamada automática de voz (AI)
T+1h post-cita: Encuesta NPS

────────────────────────────────────────────────────────────────────
FASE 3: CHECK-IN Y ATENCIÓN
────────────────────────────────────────────────────────────────────
[Paciente] → Llega y hace check-in (QR / PIN)
[Sistema] → status = CHECKED_IN → notifica al odontólogo
[Sistema] → Alerta si hay saldo pendiente o documentos por firmar

[Odontólogo] → Abre historia clínica
[DiagnosticAgent] → Carga resumen histórico + alertas de alergias
[Sistema] → status = IN_PROGRESS

[Odontólogo] → Examina y registra en odontograma digital
SI radiografía subida:
  [DiagnosticAgent] → Analiza imagen → XRayAnalysis con disclaimer
  [Odontólogo] → Valida/modifica hallazgos del agente

[Odontólogo] → Registra tratamiento realizado
[DiagnosticAgent] → Sugiere tratamientos complementarios
[Odontólogo] → Prescribe si aplica (alergias verificadas automáticamente)
[Odontólogo] → Dicta notas de evolución (transcripción AI)

────────────────────────────────────────────────────────────────────
FASE 4: CIERRE CLÍNICO
────────────────────────────────────────────────────────────────────
[Odontólogo] → Marca cita COMPLETED
[Sistema] emite: dental.core.appointment.completed

Consumidores del evento:
  → InvoiceGenerator:   crea factura borrador automáticamente
  → PatientActivity:    actualiza PLTV y last_visit_at
  → InventoryConsumer:  descuenta insumos del tratamiento
  → NPSScheduler:       programa encuesta NPS T+1h
  → MarketingAgent:     programa seguimiento post-cita
  → AnalyticsAgent:     actualiza métricas del día

────────────────────────────────────────────────────────────────────
FASE 5: FACTURACIÓN
────────────────────────────────────────────────────────────────────
[Recepcionista] → Revisa y confirma factura generada automáticamente
[Sistema] → Calcula cobertura de seguro y copago del paciente
[Paciente] → Selecciona método de pago

SI pago completo:   invoice.status = PAID → comprobante digital
SI plan de cuotas:  crea PaymentPlan → programa cobros automáticos
SI seguro total:    genera InsuranceClaim → invoice.status = PENDING_INSURANCE
SI no puede pagar:  CollectorAgent inicia campaña al día siguiente

────────────────────────────────────────────────────────────────────
FASE 6: POST-ATENCIÓN
────────────────────────────────────────────────────────────────────
T+1h:  Encuesta NPS (WhatsApp)
T+24h: Instrucciones post-tratamiento personalizadas
T+7d:  Seguimiento de tratamiento
Si NPS ≤ 6: alerta inmediata al gerente (detractor identificado)
Si plan de tratamiento incompleto: MarketingAgent programa recordatorio

EXCEPCIONES:
  No-show: T+N min sin check-in → status = NO_SHOW
    → Penalización según política → CollectorAgent si penalización
    → Liberar slot → activar lista de espera
    → PatientRiskUpdater → incrementa churn score

  Emergencia: Flag → prioridad máxima → notificación inmediata a odontólogo disponible
```

### PB-002: Proceso de Onboarding de Clínica Nueva

```
OBJETIVO: Clínica operativa en < 15 minutos

PASO 1 (2 min):  Email, nombre, nombre clínica, país, teléfono
                 → Crea tenant FREE → trial 14 días PRO

PASO 2 (10 min): WIZARD DE 8 PASOS
  1. Datos legales (NIT/RUT, razón social, dirección fiscal)
  2. Sede principal (nombre, dirección, teléfono)
  3. Horarios de atención (L-V, sábados, festivos)
  4. Sillas/boxes (nombre, equipo)
  5. Primer odontólogo (puede ser el propietario)
  6. Servicios y tarifas (importar desde plantilla estándar)
  7. Integración WhatsApp Business (QR scan o API key)
  8. Política de cancelación y no-show

PASO 3 (3 min): Import de pacientes desde Excel (plantilla)
                Activación de SchedulerAgent en modo shadow

PASO 4: Sistema operativo → guía de inicio rápido enviada al email
        Llamada de onboarding con CS agendada (planes pagos)
```

### PB-003: Proceso de Cobranza via CollectorAgent

```
TRIGGER: dental.core.billing.invoice_overdue (cron 8am + evento)

[CollectorAgent] → Perceive para cada factura vencida:
  · PLTV del paciente (ajusta agresividad: VIP = más flexible)
  · Historial de pago (¿paga tarde habitualmente?)
  · Monto (>$500 USD → escalar a humano más temprano)
  · Actividad reciente (¿estuvo en cita esta semana?)

[CollectorAgent] → Determina CollectionStrategy por aging:
  1–7 días:   FRIENDLY  · WhatsApp · link de pago · ofrece cuotas
  8–21 días:  FORMAL    · WhatsApp+SMS · tono formal · propone cuotas
  22–45 días: URGENT    · todos los canales · urgencia
  45+ días:   Escala a humano con dossier completo

SI paciente responde "no puedo pagar":
  [LLM] detecta disposición → [NegotiatePaymentPlan tool]
  → Propone plan de 3–6 cuotas según deuda
  → SI acepta → [CreatePaymentPlan tool] → campaign.status = RESOLVED

SI monto > umbral o aging > 45 sin respuesta:
  → EscalationInfo creado → WAITING_HUMAN
  → Gerente recibe en Escalation Inbox:
    conversación completa · monto · intentos · historial de pagos
```

---

## 19. ACTORES DEL SISTEMA

### 19.1 Actores Humanos

| Rol | Descripción | Módulos | Interacción con Agentes |
|-----|-------------|---------|-------------------------|
| SUPER_ADMIN | Empleado DentalOS | Global | Monitor global, desactivar agentes con problemas |
| CLINIC_OWNER | Propietario/socio | Todos | Configurar autonomía, ver todas las escalaciones |
| CLINIC_ADMIN | Gerente delegado | Todos operativos | Resolver escalaciones, métricas de agentes |
| DENTIST | Odontólogo | Agenda · Clínica · Recetas | Feedback a DiagnosticAgent, ver sus BookingSessions |
| RECEPTIONIST | Recepción | Agenda · Pacientes · Cobros | Resolver escalaciones del SchedulerAgent |
| DENTAL_ASSISTANT | Asistente clínico | Clínica · Inventario | — |
| ACCOUNTANT | Contador | Facturación · Reportes | Ver actividad del CollectorAgent |
| PATIENT | Paciente | Portal propio | Interactuar con SchedulerAgent, opt-out de agentes |

### 19.2 Actores del Sistema (Automatizados)

| Actor | Tipo | Trigger Principal | Bounded Context |
|---|---|---|---|
| SchedulerAgent | Agent Service | communication.message.received | agents/scheduler |
| CollectorAgent | Agent Service | billing.invoice.overdue + Cron 9am | agents/collector |
| InventoryAgent | Agent Service | inventory.stock.low + Cron 7am | agents/inventory |
| DiagnosticAgent | Agent Service | clinical.xray.uploaded | agents/diagnostic |
| MarketingAgent | Agent Service | patient.inactive + Cron domingo | agents/marketing |
| AnalyticsAgent | Agent Service | HTTP query + Cron lunes 8am | agents/analytics |
| ReminderWorker | Cron Job | */15 min | core/appointment |
| InvoiceGenerator | Event Handler | appointment.completed | core/billing |
| OutboxRelay | Background Process | */500ms | shared/infrastructure |

---

## 20. PLAN DE SPRINTS

### Sprint 0 — Fundamentos AaaS (2 semanas)

| ID | Tarea |
|---|---|
| S0-01 | Setup repositorio · estructura carpetas AaaS |
| S0-02 | Docker Compose completo (postgres, redis, api, agent-runner, worker, scheduler) |
| S0-03 | Viper multi-env · Zap logger · Fiber v3 middleware base (logger, recover, cors, requestid) |
| S0-04 | Migrations base + extensiones PostgreSQL (pgvector, pg_trgm) |
| S0-05 | JWE auth middleware + refresh token rotation (RTR) |
| S0-06 | Watermill con Redis Streams + Transactional Outbox relay |
| S0-07 | Rate limiting con Redis (sliding window) |
| S0-08 | Envelope estándar: SuccessResponse / ErrorResponse |
| S0-09 | **Agent Framework**: `agents/shared/domain/` completo con tests (≥90% coverage) |
| S0-10 | **AgentOrchestrator** + **AgentExecutor** con LLMClient interface (inyectable) |
| S0-11 | **ToolRegistry** + MockLLMClient determinístico para TDD |
| S0-12 | RLS policies base + middleware SetRLSContext |
| S0-13 | CI/CD GitHub Actions (test, coverage gate, lint, build, docker push) |
| S0-14 | Prometheus + Grafana + Jaeger con métricas de agentes |
| S0-15 | Wire DI setup para cada proceso cmd/ |

**Entregable:** Proyecto compilable con agent framework funcional, CI verde, coverage gate activo

---

### Sprint 1 — Clinic + Auth + Agent Control Plane (2 semanas)

| ID | Tarea |
|---|---|
| S1-01 | Dominio: Clinic · Branch · Chair · User · WorkSchedule · TreatmentCatalog |
| S1-02 | Migrations: clinics · branches · chairs · users · work_schedules · treatment_catalog |
| S1-03 | Auth completo: login · logout · refresh · forgot-password · 2FA (TOTP + backup codes) |
| S1-04 | Use cases: CreateClinic · OnboardClinic (wizard) · ConfigureBranch |
| S1-05 | Use cases: CreateUser · AssignRole · ManagePermissions |
| S1-06 | HTTP handlers CRUD: clínica · sedes · sillas · usuarios |
| S1-07 | **Agent Control Plane**: handlers para ver/configurar agentes por tenant |
| S1-08 | **Agent Feature Flags**: habilitar/deshabilitar agentes + config de autonomía |
| S1-09 | **Escalation Inbox API**: endpoints para gestionar escalaciones pendientes |
| S1-10 | Tests ≥ 90% domain, ≥ 85% use cases |

**Entregable:** Clínica configurable, usuarios y roles funcionales, panel de agentes

---

### Sprint 2 — Pacientes (2 semanas)

| ID | Tarea |
|---|---|
| S2-01 | Dominio: Patient + todos los Value Objects |
| S2-02 | Migrations: patients · patient_contacts · patient_consents |
| S2-03 | Use cases: CreatePatient · UpdatePatient · SearchPatients (fuzzy) · DetectDuplicates |
| S2-04 | Use case: ManageMinors (tutores legales) |
| S2-05 | HTTP handlers + portal del paciente (auth con OTP) |
| S2-06 | Import de pacientes desde Excel (con detección de duplicados) |
| S2-07 | Consentimientos: gestión de Ley 1581/GDPR + consentimiento para agentes |
| S2-08 | Evento: patient.created → welcome sequence |
| S2-09 | Tests completos |

**Entregable:** Gestión completa de pacientes operativa

---

### Sprint 3 — Agendamiento + SchedulerAgent (3 semanas)

| ID | Tarea |
|---|---|
| S3-01 | Dominio: Appointment · Chair · Schedule · Slot · WaitlistEntry |
| S3-02 | Migrations: appointments · waitlist_entries · booking_sessions |
| S3-03 | Use cases: BookAppointment · CancelAppointment · GetAvailableSlots · CheckIn · MarkNoShow |
| S3-04 | Use cases: RecurringAppointments · EmergencyAppointment |
| S3-05 | HTTP handlers + WebSocket agenda en tiempo real |
| S3-06 | Cron: ReminderWorker completo (72h · 24h · 2h · voz) + DetectNoShows |
| S3-07 | Lista de espera con activación automática al cancelar |
| S3-08 | **SchedulerAgent domain**: BookingSession + escalation rules + tests |
| S3-09 | **SchedulerAgent tools**: 9 tools implementadas con sus tests |
| S3-10 | **SchedulerAgent LLM integration**: system prompt + tool calling |
| S3-11 | **SchedulerAgent event handler**: communication.message.received |
| S3-12 | **Modo Shadow**: agente procesa pero humano confirma (para onboarding) |
| S3-13 | Tests de integración SchedulerAgent con MockLLM |

**Entregable:** Agenda completa con recordatorios + SchedulerAgent operativo

---

### Sprint 4 — Historia Clínica + DiagnosticAgent (3 semanas)

| ID | Tarea |
|---|---|
| S4-01 | Dominio: ClinicalRecord · Odontogram · TreatmentPlan · Prescription · Attachment |
| S4-02 | Migrations: clinical_records · evolutions · treatment_plans · prescriptions · attachments · xray_analyses |
| S4-03 | Use cases: CreateRecord · UpdateOdontogram · CreateTreatmentPlan · AddPrescription |
| S4-04 | Use case: SignClinicalRecord (firma digital inmutable) |
| S4-05 | HTTP handlers + generación PDF odontograma y plan de tratamiento |
| S4-06 | Consentimientos informados con firma digital (tablet/SMS OTP) |
| S4-07 | Almacenamiento MinIO: imágenes clínicas cifradas |
| S4-08 | **DiagnosticAgent domain**: XRayAnalysis · MedicalDisclaimer (inmutable) · tests |
| S4-09 | **DiagnosticAgent tools**: AnalyzeXRay (OpenAI Vision) · CheckDrugInteractions · SuggestTreatments |
| S4-10 | **DiagnosticAgent**: transcripción de voz + notas clínicas estructuradas |
| S4-11 | **DiagnosticAgent RAG**: clinical knowledge store con pgvector |
| S4-12 | **Feedback loop**: validación del odontólogo alimenta futuros análisis |
| S4-13 | Tests completos del dominio clínico y del agente |

**Entregable:** HCE completa con asistencia AI y DiagnosticAgent operativo

---

### Sprint 5 — Facturación + CollectorAgent (3 semanas)

| ID | Tarea |
|---|---|
| S5-01 | Dominio: Invoice · Payment · PaymentPlan · InsuranceClaim |
| S5-02 | Migrations: invoices · invoice_items · payments · payment_plans · insurance_claims · collection_activities |
| S5-03 | Use cases: GenerateInvoice · ApplyPayment · CreatePaymentPlan · ProcessScheduledPayment |
| S5-04 | Use case: CreateInsuranceClaim · ApplyInsurancePayment |
| S5-05 | PSP: Stripe + Wompi (tokenización de tarjeta) |
| S5-06 | Cron: MarkOverdueInvoices · ProcessScheduledPayments · DailyClosing |
| S5-07 | Generación PDF de facturas + comprobante digital al paciente |
| S5-08 | **CollectorAgent domain**: CollectionCampaign · Strategy · PaymentNegotiation + tests |
| S5-09 | **CollectorAgent tools**: 7 tools implementadas |
| S5-10 | **CollectorAgent event handler**: billing.invoice.overdue |
| S5-11 | **CollectorAgent cron**: daily_collection_run |
| S5-12 | Facturación electrónica (DIAN Colombia) |
| S5-13 | Reporte: aging de cartera y cierre de caja diario |
| S5-14 | Tests completos |

**Entregable:** Facturación automatizada con CollectorAgent operativo

---

### Sprint 6 — Inventario + InventoryAgent (2 semanas)

| ID | Tarea |
|---|---|
| S6-01 | Dominio: Product · StockMovement · PurchaseOrder · Supplier · StockLocation |
| S6-02 | Migrations: suppliers · products · stock_levels · stock_movements · purchase_orders |
| S6-03 | Use cases: UpdateStock · CreatePurchaseOrder · ReceivePO · AutoConsumeByAppointment |
| S6-04 | HTTP handlers: inventario + proveedores + órdenes de compra |
| S6-05 | **InventoryAgent domain**: ConsumptionForecast · PurchaseRecommendation + tests |
| S6-06 | **InventoryAgent tools**: 6 tools (stock, citas próximas, proyección, OC, comparar proveedores) |
| S6-07 | **InventoryAgent cron**: daily_analysis_job |
| S6-08 | Alertas: stock crítico (WhatsApp) · stock bajo (email) · vencimiento próximo |
| S6-09 | Tests completos |

**Entregable:** Inventario automatizado con InventoryAgent operativo

---

### Sprint 7 — Marketing + MarketingAgent (2 semanas)

| ID | Tarea |
|---|---|
| S7-01 | Dominio: Campaign · PatientSegment · Referral · NPSResponse |
| S7-02 | Migrations: campaigns · nps_responses · notification_log |
| S7-03 | Integraciones: WhatsApp Business API · SendGrid · Twilio |
| S7-04 | Bandeja de entrada unificada (inbox multicanal) |
| S7-05 | **MarketingAgent domain**: RetentionCampaign · CampaignVariant (A/B) + tests |
| S7-06 | **MarketingAgent tools**: 7 tools incluyendo generación de mensaje personalizado (LLM) |
| S7-07 | **MarketingAgent cron**: segmentación semanal + campañas de cumpleaños |
| S7-08 | NPS automático post-cita + dashboard + detección de detractores |
| S7-09 | Programa de referidos con tracking de conversiones |
| S7-10 | Tests completos |

**Entregable:** CRM automatizado con MarketingAgent + campañas multicanal

---

### Sprint 8 — Analytics + AnalyticsAgent (2 semanas)

| ID | Tarea |
|---|---|
| S8-01 | Vistas materializadas PostgreSQL para métricas (daily_summaries, kpi_snapshots) |
| S8-02 | Migrations: nl_queries |
| S8-03 | HTTP handlers: reportes con filtros flexibles + exportación PDF/Excel |
| S8-04 | Dashboard ejecutivo en tiempo real (WebSocket updates) |
| S8-05 | **AnalyticsAgent domain**: NaturalLanguageQuery · SafeSQL (validador) + tests |
| S8-06 | **AnalyticsAgent text-to-SQL**: generación + validación de seguridad (solo SELECT + clinic_id) |
| S8-07 | **AnalyticsAgent**: informe semanal automático (email al propietario) |
| S8-08 | Integración Google Data Studio / Power BI (API de datos) |
| S8-09 | Cron: actualización de vistas materializadas |
| S8-10 | Tests con casos de inyección SQL intentada (debe rechazar) |

**Entregable:** Analytics completo con AnalyticsAgent y reportes automáticos

---

### Sprint 9 — Portal del Paciente + Mobile (3 semanas)

| ID | Tarea |
|---|---|
| S9-01 | Auth del paciente (email/teléfono + OTP sin contraseña) |
| S9-02 | Portal: historial de citas · autoagendamiento · pago de facturas |
| S9-03 | Portal: historial clínico básico · actualizar datos de contacto |
| S9-04 | Check-in digital con QR (genera token de 64 chars, expira en 2h) |
| S9-05 | Push notifications (FCM/APNs) |
| S9-06 | Firma digital de consentimientos en tablet |
| S9-07 | **AgentConversationHistory**: paciente ve sus interacciones con agentes |
| S9-08 | Pago de facturas desde portal (integración PSP) |

**Entregable:** Portal del paciente funcional

---

### Sprint 10 — Superadmin + SaaS + Observabilidad (2 semanas)

| ID | Tarea |
|---|---|
| S10-01 | Panel superadmin: gestión de tenants · monitoreo de uso · soporte |
| S10-02 | Stripe Billing: suscripciones · webhooks · feature flags por plan |
| S10-03 | **Agent billing**: tracking de tokens LLM consumidos por tenant (para billing) |
| S10-04 | **Grafana dashboards**: uno por agente (tasks/h, escalaciones, tokens, cost USD) |
| S10-05 | **Distributed tracing**: trazas E2E de AgentTasks completas en Jaeger |
| S10-06 | Documentación API (Swagger/OpenAPI 3.1 auto-generada) |
| S10-07 | Tests de regresión E2E (booking_flow, collection_flow, diagnostic_flow) |
| S10-08 | Pen test básico (OWASP Top 10) + hardening review |

**Entregable:** Plataforma SaaS lista para producción y venta

---

## 21. CONVENCIONES Y REGLAS ARQUITECTURALES

### 21.1 Naming

```
Tablas DB:             snake_case plural          (agent_tasks, booking_sessions)
Columnas DB:           snake_case                 (agent_name, clinic_id)
Go Aggregates:         PascalCase                 (AgentTask, BookingSession)
Go Interfaces (ports): PascalCase + noun          (AgentTaskRepository, LLMClient)
Go Use Cases:          PascalCase + "UseCase"     (BookAppointmentUseCase)
Go Handlers:           PascalCase + "Handler"     (AppointmentHandler)
Go Mocks:              "Mock" + Interface         (MockLLMClient)
Go Test files:         {file}_test.go             (black-box: _external_test.go)
API endpoints:         kebab-case plural           (/agents/scheduler/sessions)
Watermill topics:      dot.notation               (dental.agent.scheduler.session_event)
Redis keys:            colon:notation             (clinic:{id}:agent:{name}:memory:{subject})
Agent names:           const AgentScheduler, AgentCollector, etc.
Tool names:            const ToolBookAppointment, ToolGetAvailableSlots, etc.
Error codes:           UPPER con prefijo           (AGT_001, AUTH_004, BUS_007)
```

### 21.2 Reglas Arquitecturales Estrictas

```
REGLA-01: El domain layer NO importa nada de infrastructure o interfaces.
          Solo puede importar del shared kernel.

REGLA-02: Los agentes (agents/*) NO acceden directamente a repositorios del
          core domain. Se comunican exclusivamente via:
            a) Tool implementations (que usan application ports del core)
            b) Eventos de dominio (EDA)

REGLA-03: Ningún agente ejecuta queries a la DB sin el clinic_id configurado
          en el RLS context (SET LOCAL). El AgentExecutor lo garantiza.

REGLA-04: El DiagnosticAgent SIEMPRE incluye MedicalDisclaimer en XRayAnalysis.
          El Disclaimer es un Value Object inmutable — no es configurable por el cliente.

REGLA-05: El AnalyticsAgent SOLO puede ejecutar SELECT.
          El query_validator rechaza DML/DDL sin excepción.
          Siempre incluye filtro por clinic_id. Siempre usa read-replica.

REGLA-06: Todo AgentTask se persiste (Outbox) ANTES de enviarse al AgentRunner.
          Si el runner falla, el task puede reintentarse desde la DB.

REGLA-07: Las Tool implementations son las únicas que pueden cruzar bounded
          contexts. Un tool del SchedulerAgent puede usar el AppointmentService.

REGLA-08: Los mocks en tests siempre mockean INTERFACES (puertos).
          Nunca implementaciones concretas.

REGLA-09: Cada Cron Job usa distributed lock (Redis SETNX + TTL) para evitar
          doble ejecución al escalar horizontalmente.

REGLA-10: PII en logs de agentes está masked.
          Solo IDs en logs — nunca nombres, teléfonos ni datos médicos en texto plano.

REGLA-11: Si el LLM falla → el agente crea EscalationInfo (REASON: SERVICE_UNAVAILABLE)
          y escala a humano. Nunca devuelve error 500 al cliente por falla del LLM.

REGLA-12: Las API keys del LLM (OpenAI/Anthropic) NUNCA van en variables de entorno
          directas en producción. Solo se leen desde Vault.
```

### 21.3 Configuración (Viper)

```yaml
# config.prod.yaml (extracto de claves críticas)
app:
  name: "DentalOS"
  env: "production"
  port: 3000

agents:
  runner:
    concurrency: 10              # tasks paralelas por instancia de agent-runner
    poll_interval: "500ms"
    default_timeout: "60s"
  llm:
    provider: "openai"
    api_key: "${OPENAI_API_KEY}" # en Vault en producción
    model: "gpt-4o"
    vision_model: "gpt-4o"
    embedding_model: "text-embedding-3-large"
    max_tokens: 4096
    timeout: "30s"
  circuit_breaker:
    failure_threshold: 5
    reset_timeout: "2m"
  escalation:
    default_deadline: "4h"
    notification_channels: ["whatsapp", "email"]

auth:
  access_token_ttl: "15m"
  refresh_token_ttl: "720h"
  cookie_domain: ".dentalos.app"
  cookie_secure: true
  private_key_path: "/run/secrets/jwe_private_key.pem"
  public_key_path: "/run/secrets/jwe_public_key.pem"
```

### 21.4 Makefile

```makefile
.PHONY: dev build test test-unit test-integration lint generate migrate swagger

dev:
	docker compose -f docker-compose.dev.yml up --build

test-unit:
	go test ./internal/... -race -short -tags unit \
	  -coverprofile=coverage.out -covermode=atomic

test-integration:
	go test ./tests/integration/... -race -tags integration -timeout 5m

test: test-unit test-integration

test-coverage-gate:
	go test ./internal/... -coverprofile=coverage.out
	@COVERAGE=$$(go tool cover -func=coverage.out | grep "^total" | awk '{print $$3}' | tr -d '%'); \
	if [ "$$(echo "$$COVERAGE < 80" | bc)" = "1" ]; then \
	  echo "Coverage $$COVERAGE% < 80% — BUILD FAILED"; exit 1; \
	fi

migrate-up:
	migrate -path migrations -database "$(DATABASE_URL)" up

migrate-down:
	migrate -path migrations -database "$(DATABASE_URL)" down 1

generate:
	sqlc generate && wire ./...

lint:
	golangci-lint run ./...

swagger:
	swag init -g cmd/api/main.go -o docs/swagger

agent-status:
	@psql "$(DATABASE_URL)" -c \
	  "SELECT agent_name, status, count(*) FROM agent_tasks \
	   WHERE created_at > NOW() - INTERVAL '24h' \
	   GROUP BY 1,2 ORDER BY 1,2;"

logs:
	docker compose logs -f api agent-runner worker scheduler
```

---

*DentalOS v3.0.0 — Especificación Técnica Consolidada y Definitiva*

*Esta especificación integra y supera a dental_clinic_saas_spec.md (v1) y dentalos_aaas_spec.md (v2), incorporando el schema SQL de producción.*

*Cada sprint inicia con revisión de este documento y alineación del equipo. Los tickets del backlog hacen referencia a los IDs de esta especificación (RF-*, S*-*, AGT-*, RNF-*).*
