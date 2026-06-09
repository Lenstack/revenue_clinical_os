# ESPECIFICACIÓN TÉCNICA — DentalOS SaaS Revenue Platform
**Versión:** 1.0.0  
**Clasificación:** Confidencial — Documento Técnico Interno  
**Stack:** Go · PostgreSQL (RLS) · Redis · Watermill (EDA) · Fiber v3 · Docker  
**Arquitectura:** Clean Architecture · DDD · SOLID · TDD · Event-Driven

---

## TABLA DE CONTENIDOS

1. [Resumen Ejecutivo](#1-resumen-ejecutivo)
2. [Objetivos de Negocio y KPIs](#2-objetivos-de-negocio-y-kpis)
3. [Arquitectura del Sistema](#3-arquitectura-del-sistema)
4. [Stack Tecnológico](#4-stack-tecnológico)
5. [Modelo de Dominio (DDD)](#5-modelo-de-dominio-ddd)
6. [Requerimientos Funcionales por Módulo](#6-requerimientos-funcionales-por-módulo)
7. [Requerimientos No Funcionales](#7-requerimientos-no-funcionales)
8. [AI Agents — Definición y Arquitectura](#8-ai-agents--definición-y-arquitectura)
9. [Procesos de Negocio Detallados](#9-procesos-de-negocio-detallados)
10. [Actores del Sistema](#10-actores-del-sistema)
11. [Seguridad: JWE, Roles y Permisos](#11-seguridad-jwe-roles-y-permisos)
12. [Estándar de Respuesta de Endpoints](#12-estándar-de-respuesta-de-endpoints)
13. [Arquitectura EDA con Watermill](#13-arquitectura-eda-con-watermill)
14. [Infraestructura: Docker y Cron Jobs](#14-infraestructura-docker-y-cron-jobs)
15. [Plan de Sprints](#15-plan-de-sprints)
16. [Esquemas de Base de Datos](#16-esquemas-de-base-de-datos)
17. [Estructura de Proyecto Go](#17-estructura-de-proyecto-go)
18. [Anexos y Convenciones](#18-anexos-y-convenciones)

---

## 1. RESUMEN EJECUTIVO

**DentalOS** es una plataforma SaaS multi-tenant diseñada para clínicas odontológicas. Su objetivo central es automatizar, optimizar y digitalizar todos los procesos operativos y de negocio de una clínica dental, integrando AI Agents donde se maximice el retorno de inversión. El sistema reduce costos operativos en un 40–60%, incrementa los ingresos mediante gestión proactiva de citas y cobros, y libera al personal clínico de tareas administrativas repetitivas.

### Propuesta de Valor Principal

| Área | Situación Actual (Pain) | Solución DentalOS |
|------|------------------------|-------------------|
| Agendamiento | Manual, llamadas, WhatsApp | AI Agent 24/7 + autoagendamiento |
| Recordatorios | Personal llama a pacientes | Automatización multicanal |
| Cobros | Seguimiento manual | AI Agent de cobranza proactiva |
| Inventario | Hojas de cálculo | Gestión automática con alertas |
| Diagnóstico | Solo con odontólogo presente | AI-assist radiografía + historial |
| Reportes | Manuales, tardíos | Dashboards en tiempo real |
| No-shows | 15–25% sin sistema | Reducción a <5% con confirmaciones |
| Fidelización | Reactiva | Proactiva con scoring y campañas |

---

## 2. OBJETIVOS DE NEGOCIO Y KPIs

### Objetivos Primarios

- **Reducir costos operativos:** ≥40% en personal administrativo mediante automatización
- **Reducir no-shows:** De ~20% a <5% con recordatorios inteligentes y penalizaciones
- **Incrementar ticket promedio:** +25% mediante sugerencias de tratamientos complementarios
- **Acelerar cobros:** Reducir cartera vencida >30 días en 70%
- **Maximizar ocupación:** Tasa de ocupación de sillas ≥85%

### KPIs por Módulo

```
AGENDAMIENTO
  - Tasa de autoagendamiento online: >60%
  - Tiempo de confirmación de cita: <2 min (AI Agent)
  - Tasa de no-show: <5%
  - Lead-to-appointment conversion: >35%

CLÍNICO
  - Tiempo promedio de ingreso de odontograma: <5 min
  - Adherencia a planes de tratamiento: >80%
  - Tiempo entre diagnóstico y inicio de tratamiento: <7 días

FACTURACIÓN Y COBROS
  - Días de cartera (DSO): <15 días
  - Tasa de cobro primer intento: >70%
  - Tiempo de facturación post-cita: <5 min (automático)
  - Tasa de recuperación deuda vencida: >60%

INVENTARIO
  - Stockout crítico: 0 eventos/mes
  - Rotación de inventario: optimizada por AI
  - Reducción de desperdicio: >30%

MARKETING Y RETENCIÓN
  - Tasa de retorno paciente: >75% en 12 meses
  - NPS promedio: >70
  - Tasa de reactivación pacientes inactivos: >25%
```

---

## 3. ARQUITECTURA DEL SISTEMA

### 3.1 Vista de Alto Nivel

```
┌─────────────────────────────────────────────────────────────────┐
│                        CLIENT LAYER                              │
│  Web App (React/Next.js)  │  Mobile (React Native)  │  API Pub  │
└────────────────┬────────────────────────┬───────────────────────┘
                 │                        │
┌────────────────▼────────────────────────▼───────────────────────┐
│                    API GATEWAY (Fiber v3)                         │
│  Rate Limiting · Auth Middleware · RBAC · Request Validation      │
│  JWE Secure Cookies · Request ID · Correlation ID · Zap Logger    │
└──────────────┬──────────────────────────────────────────────────┘
               │
┌──────────────▼──────────────────────────────────────────────────┐
│                    APPLICATION CORE                               │
│  ┌──────────────┐  ┌─────────────────┐  ┌────────────────────┐  │
│  │  HTTP Layer  │  │  Event Bus      │  │   Cron Scheduler   │  │
│  │  (Handlers)  │  │  (Watermill)    │  │   (robfig/cron)    │  │
│  └──────┬───────┘  └───────┬─────────┘  └────────┬───────────┘  │
│         │                  │                      │               │
│  ┌──────▼──────────────────▼──────────────────────▼───────────┐  │
│  │                  USE CASES / APPLICATION SERVICES           │  │
│  └──────────────────────────┬──────────────────────────────────┘  │
│  ┌───────────────────────────▼────────────────────────────────┐  │
│  │                  DOMAIN LAYER (DDD)                         │  │
│  │   Entities · Aggregates · Value Objects · Domain Events     │  │
│  │   Domain Services · Repositories (interfaces)               │  │
│  └───────────────────────────┬────────────────────────────────┘  │
│  ┌───────────────────────────▼────────────────────────────────┐  │
│  │                  INFRASTRUCTURE LAYER                        │  │
│  │   PostgreSQL (RLS) · Redis · Watermill · External APIs       │  │
│  │   AI Provider (OpenAI/Anthropic) · SMS/Email/WhatsApp        │  │
│  └──────────────────────────────────────────────────────────  ┘  │
└─────────────────────────────────────────────────────────────────┘
               │
┌──────────────▼──────────────────────────────────────────────────┐
│                    AI AGENTS LAYER                                │
│  ┌─────────────────┐  ┌──────────────┐  ┌─────────────────────┐ │
│  │ Scheduling Agent│  │Billing Agent │  │ Diagnostic Agent    │ │
│  │ (24/7 chatbot)  │  │(collections) │  │ (X-ray analysis)    │ │
│  └─────────────────┘  └──────────────┘  └─────────────────────┘ │
│  ┌─────────────────┐  ┌──────────────┐  ┌─────────────────────┐ │
│  │ Inventory Agent │  │ Marketing    │  │ Analytics Agent     │ │
│  │ (auto-purchase) │  │ Agent (CRM)  │  │ (insights & alerts) │ │
│  └─────────────────┘  └──────────────┘  └─────────────────────┘ │
└─────────────────────────────────────────────────────────────────┘
```

### 3.2 Arquitectura Multi-Tenant

```
Tenant Isolation Strategy:
  - Row-Level Security (RLS) en PostgreSQL: política por clinic_id
  - JWT Claims: { clinic_id, user_id, role, permissions[] }
  - Redis Namespacing: "clinic:{clinic_id}:session:{session_id}"
  - Watermill Topics: "clinic.{clinic_id}.{domain}.{event}"
  - Storage: /uploads/{clinic_id}/{year}/{month}/

Tenant Tiers:
  FREE:     1 odontólogo, 100 pacientes/mes, módulos básicos
  STARTER:  3 odontólogos, 500 pacientes/mes, sin AI Agents
  PRO:      10 odontólogos, ilimitado, AI Agents básicos
  ENTERPRISE: ilimitado, todos AI Agents, white-label, SLA 99.9%
```

### 3.3 Clean Architecture — Capas

```
cmd/
  api/main.go          ← Composition Root
  worker/main.go       ← Event Worker Process
  scheduler/main.go    ← Cron Job Process

internal/
  domain/              ← DOMAIN LAYER (sin dependencias externas)
    appointment/       ← Bounded Context: Agendamiento
    patient/           ← Bounded Context: Pacientes
    clinical/          ← Bounded Context: Clínico
    billing/           ← Bounded Context: Facturación
    inventory/         ← Bounded Context: Inventario
    clinic/            ← Bounded Context: Clínica (tenant)
    
  application/         ← APPLICATION LAYER
    appointment/usecases/
    patient/usecases/
    clinical/usecases/
    billing/usecases/
    
  infrastructure/      ← INFRASTRUCTURE LAYER
    postgres/
    redis/
    watermill/
    ai/
    notifications/
    storage/
    
  interfaces/          ← INTERFACE LAYER
    http/handlers/
    http/middleware/
    http/dto/
    events/handlers/
    cron/jobs/
```

---

## 4. STACK TECNOLÓGICO

### 4.1 Backend

| Componente | Tecnología | Versión | Propósito |
|---|---|---|---|
| Lenguaje | Go | 1.26+ | Backend principal |
| Web Framework | Fiber | v3.x | HTTP server, routing, middleware |
| ORM/Query Builder | sqlc + pgx | latest | Queries type-safe |
| Message Broker | Watermill | latest | EDA pub/sub |
| Cache / Sessions | Redis | 7.x | Cache, rate limiting, sessions |
| Config | Viper | latest | Configuración multi-env |
| Logger | Zap | latest | Logging estructurado |
| Validator | validator/v10 | v10 | Validación de structs |
| Auth | JWE (go-jose/v4) | v4 | Tokens cifrados en cookies seguras |
| Migrations | golang-migrate | latest | DB migrations versionadas |
| Dependency Injection | Fx(uber/fx) | latest | Inyección de dependencias, lifecycle management y composición modular de servicios |
| Testing | testify + gomock | latest | TDD |
| AI Agent Framework | Google ADK | latest | Orquestación de AI Agents |
| Scheduler | robfig/cron | v3 | Cron jobs |


### 4.2 Base de Datos

```sql
-- PostgreSQL 16+
-- Extensiones requeridas
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";
CREATE EXTENSION IF NOT EXISTS "pg_trgm";      -- búsqueda full-text
CREATE EXTENSION IF NOT EXISTS "unaccent";     -- búsqueda sin tildes
CREATE EXTENSION IF NOT EXISTS "pg_cron";      -- cron jobs en DB
CREATE EXTENSION IF NOT EXISTS "vector";       -- pgvector para embeddings AI
```

### 4.3 Infraestructura

| Componente | Tecnología | Propósito |
|---|---|---|
| Containerización | Docker + Docker Compose | Dev y producción |
| Reverse Proxy | Traefik v3 | SSL, routing, load balancing |
| Observabilidad | OpenTelemetry + Jaeger | Tracing distribuido |
| Métricas | Prometheus + Grafana | Métricas del sistema |
| Almacenamiento | MinIO / S3 | Imágenes, documentos, radiografías |
| CI/CD | GitHub Actions | Pipeline automático |
| Secrets | HashiCorp Vault | Gestión de secretos |

---

## 5. MODELO DE DOMINIO (DDD)

### 5.1 Bounded Contexts y Relaciones

```
┌─────────────────────────────────────────────────────────────────┐
│                    BOUNDED CONTEXTS MAP                           │
│                                                                   │
│  ┌──────────────┐     ┌──────────────┐     ┌──────────────────┐  │
│  │    CLINIC    │─────│   PATIENT    │─────│   APPOINTMENT    │  │
│  │  (Tenant)    │     │  (Paciente)  │     │  (Agendamiento)  │  │
│  └──────────────┘     └──────┬───────┘     └────────┬─────────┘  │
│                              │                       │             │
│  ┌──────────────┐     ┌──────▼───────┐     ┌────────▼─────────┐  │
│  │  INVENTORY   │     │  CLINICAL    │─────│    BILLING       │  │
│  │  (Stock)     │     │  (Historia   │     │  (Facturación)   │  │
│  └──────────────┘     │   Clínica)   │     └──────────────────┘  │
│                        └──────────────┘                           │
│  ┌──────────────┐     ┌──────────────┐     ┌──────────────────┐  │
│  │  MARKETING   │     │     AI       │     │    ANALYTICS     │  │
│  │   (CRM)      │     │   AGENTS     │     │   (Reportes)     │  │
│  └──────────────┘     └──────────────┘     └──────────────────┘  │
└─────────────────────────────────────────────────────────────────┘
```

### 5.2 Aggregates Principales

```go
// =============================================
// AGGREGATE: Appointment
// =============================================
type Appointment struct {
    ID              AppointmentID
    ClinicID         ClinicID
    PatientID        PatientID
    DentistID        DentistID
    TreatmentIDs     []TreatmentID
    Status           AppointmentStatus   // SCHEDULED|CONFIRMED|IN_PROGRESS|COMPLETED|CANCELLED|NO_SHOW
    ScheduledAt      time.Time
    Duration         time.Duration
    ChairID          ChairID
    Notes            string
    RemindersSent    []ReminderLog
    CheckInAt        *time.Time
    StartedAt        *time.Time
    CompletedAt      *time.Time
    CancellationReason *string
    NoShowPenalty    *Money
    CreatedBy        UserID
    Source           BookingSource       // WALK_IN|ONLINE|AI_AGENT|PHONE|WHATSAPP
    DomainEvents     []DomainEvent
}

// =============================================
// AGGREGATE: Patient
// =============================================
type Patient struct {
    ID               PatientID
    ClinicID         ClinicID
    PersonalInfo     PersonalInfo        // Value Object
    ContactInfo      ContactInfo         // Value Object
    MedicalHistory   MedicalHistory      // Value Object
    InsuranceInfo    *InsuranceInfo      // Value Object
    LifetimeValue    Money
    RiskScore        PatientRiskScore    // AI calculado
    LastVisit        *time.Time
    NextVisit        *time.Time
    Status           PatientStatus       // ACTIVE|INACTIVE|PROSPECT|BLACKLISTED
    ConsentForms     []ConsentForm
    Tags             []Tag
    DomainEvents     []DomainEvent
}

// =============================================
// AGGREGATE: ClinicalRecord
// =============================================
type ClinicalRecord struct {
    ID               ClinicalRecordID
    ClinicID         ClinicID
    PatientID        PatientID
    AppointmentID    AppointmentID
    DentistID        DentistID
    Odontogram       Odontogram          // Value Object complejo
    Diagnosis        []Diagnosis
    TreatmentPlan    *TreatmentPlan      // Aggregate raíz
    Prescriptions    []Prescription
    Attachments      []Attachment        // radiografías, fotos
    AIInsights       []AIInsight         // recomendaciones IA
    Vitals           *Vitals
    CreatedAt        time.Time
    SignedAt         *time.Time          // firma digital
    DomainEvents     []DomainEvent
}

// =============================================
// AGGREGATE: Invoice
// =============================================
type Invoice struct {
    ID               InvoiceID
    ClinicID         ClinicID
    PatientID        PatientID
    AppointmentID    *AppointmentID
    Items            []InvoiceItem
    Subtotal         Money
    Discounts        []Discount
    Taxes            []Tax
    Total            Money
    PaidAmount       Money
    BalanceDue       Money
    Status           InvoiceStatus       // DRAFT|ISSUED|PARTIAL|PAID|OVERDUE|CANCELLED
    PaymentPlan      *PaymentPlan
    Payments         []Payment
    IssuedAt         time.Time
    DueDate          time.Time
    RemindersSent    []CollectionActivity
    DomainEvents     []DomainEvent
}
```

---

## 6. REQUERIMIENTOS FUNCIONALES POR MÓDULO

### MÓDULO 1: GESTIÓN DE CLÍNICA (TENANT) — Sprint 1

**RF-CLINIC-001:** El sistema debe permitir el registro y onboarding de una clínica con configuración completa en menos de 15 minutos mediante un wizard guiado.

**RF-CLINIC-002:** Cada clínica debe poder configurar:
- Datos legales (NIT/RUT, razón social, dirección fiscal)
- Múltiples sedes (branches) bajo el mismo tenant
- Horarios de atención por sede y día
- Sillas/boxes disponibles con nombre, equipo asociado, y especialidad
- Tipos de seguro aceptados
- Política de cancelación y no-show
- Porcentaje de comisión por odontólogo
- Plantillas de comunicación (SMS, Email, WhatsApp)
- Tarifario de servicios personalizable
- Logotipo, colores y personalización

**RF-CLINIC-003:** El sistema debe soportar múltiples sedes con inventario, personal y agendas independientes pero reportes consolidados.

**RF-CLINIC-004:** El módulo debe registrar y gestionar el personal:
- Odontólogos (con especialidades, número de licencia, comisiones)
- Asistentes dentales (asignación a odontólogos)
- Recepcionistas
- Administradores
- Propietarios/Socios

**RF-CLINIC-005:** El sistema debe generar configuración automática de horarios disponibles basada en días hábiles y horarios del personal.

---

### MÓDULO 2: GESTIÓN DE PACIENTES — Sprint 2

**RF-PAT-001:** El sistema debe registrar pacientes con toda la información requerida por normativas locales de salud.

**RF-PAT-002:** El registro incluye:
- Datos personales completos (nombre, documento, fecha nacimiento, género)
- Contacto (teléfono, email, dirección, contacto de emergencia)
- Historia médica relevante (alergias, enfermedades, medicamentos actuales)
- Seguro médico/dental (aseguradora, número de póliza, vigencia, coberturas)
- Consentimiento de tratamiento de datos (GDPR/Ley 1581)
- Fotos del paciente (opcional)
- Cómo llegó (referido por, medio publicitario)

**RF-PAT-003:** El sistema debe detectar pacientes duplicados por documento o nombre+fecha nacimiento y alertar antes de crear un nuevo registro.

**RF-PAT-004:** Búsqueda avanzada de pacientes con:
- Búsqueda por nombre, apellido, documento, teléfono (búsqueda fuzzy con pg_trgm)
- Filtros por estado, última visita, saldo pendiente, odontólogo tratante
- Búsqueda por voz (AI Agent)

**RF-PAT-005:** El sistema debe calcular automáticamente el **Patient Lifetime Value (PLTV)** y **Churn Risk Score** usando AI, actualizados después de cada interacción.

**RF-PAT-006:** Gestión de menores de edad con tutores/representantes legales vinculados.

**RF-PAT-007:** Portal del paciente (web/app) para:
- Ver historial de citas
- Agendar citas
- Ver historial clínico básico
- Pagar facturas pendientes
- Actualizar datos personales

---

### MÓDULO 3: AGENDAMIENTO INTELIGENTE — Sprint 3

**RF-AGD-001:** El sistema debe gestionar una agenda visual tipo calendario por odontólogo, sede y silla, con vistas: día, semana, mes.

**RF-AGD-002:** Agendamiento con validaciones automáticas:
- Verificar disponibilidad del odontólogo (horario laboral, citas existentes, bloqueos)
- Verificar disponibilidad de la silla/box
- Verificar duración del tratamiento vs espacio disponible
- Detectar conflictos y sugerir alternativas
- Validar que el odontólogo tiene la especialidad requerida para el tratamiento

**RF-AGD-003:** El sistema debe soportar:
- Citas únicas
- Citas recurrentes (check-ups periódicos, tratamientos de ortodoncia, etc.)
- Citas encadenadas (ej: preparación + colocación de corona)
- Bloqueos de agenda (vacaciones, capacitación, reuniones)
- Citas de emergencia (inserción prioritaria)

**RF-AGD-004 (AI):** AI Agent de Agendamiento disponible 24/7 que:
- Responde en WhatsApp, SMS y widget web
- Entiende peticiones en lenguaje natural ("quiero una cita para el martes")
- Propone slots disponibles considerando preferencias del paciente
- Confirma la cita y la crea en el sistema
- Maneja reagendamientos y cancelaciones
- Escala a humano si no puede resolver

**RF-AGD-005:** Sistema de recordatorios multicapa automatizados:
- T-72h: Recordatorio inicial (WhatsApp/Email)
- T-24h: Confirmación requerida (WhatsApp con botones Confirmar/Cancelar/Reagendar)
- T-2h: Recordatorio final (SMS)
- No confirmada T-4h antes: Llamada automática (AI voice call)
- Post-cita T+1h: Encuesta de satisfacción

**RF-AGD-006:** Sistema de lista de espera: cuando se cancela una cita, el AI Agent notifica automáticamente a pacientes en lista de espera por el mismo tratamiento/slot similar.

**RF-AGD-007:** Check-in digital: QR code o PIN para que el paciente confirme llegada desde su teléfono desde sala de espera.

**RF-AGD-008:** El sistema debe calcular y notificar automáticamente el tiempo de espera estimado cuando hay retrasos.

**RF-AGD-009:** Gestión de no-shows:
- Registro automático si el paciente no llega en N minutos configurables
- Aplicación automática de penalización según política de la clínica
- Historial de no-shows por paciente visible al agendar
- Alerta al recepcionista al tercer no-show consecutivo

---

### MÓDULO 4: HISTORIA CLÍNICA ELECTRÓNICA — Sprint 4

**RF-CLI-001:** Historia clínica electrónica completa por paciente con versioning e inmutabilidad (solo append).

**RF-CLI-002:** Odontograma interactivo digital:
- Representación visual completa de 32 piezas dentales (dentición adulto y decidua)
- Estados por pieza: sano, caries, obturado, extraído, corona, implante, fractura, etc.
- Registro de trabajo realizado por visita
- Vista histórica (evolución en el tiempo)
- Generación de imagen exportable PDF

**RF-CLI-003:** Plan de tratamiento:
- Creación de planes multi-fase con secuencia y prioridad
- Estimación de costo por fase
- Generación automática de presupuesto firmable digitalmente
- Seguimiento de avance del plan
- Comparativa antes/después con fotos

**RF-CLI-004 (AI):** AI Assist clínico:
- Sugerencias de tratamientos complementarios basadas en diagnóstico actual
- Alertas de inconsistencias en el plan de tratamiento
- Análisis básico de radiografías (detección de caries, anomalías) — asistencia, no diagnóstico definitivo
- Embeddings de historial para búsqueda semántica
- Generación de notas clínicas por dictado de voz + corrección AI

**RF-CLI-005:** Prescripciones digitales con:
- Catálogo de medicamentos frecuentes en odontología
- Verificación de alergias del paciente
- Firma digital del odontólogo
- Generación de PDF con código QR de verificación

**RF-CLI-006:** Gestión de imágenes clínicas:
- Upload de radiografías (DICOM simplificado o JPEG/PNG)
- Organización por fecha y tipo
- Anotaciones sobre imágenes
- Comparativa múltiples radiografías
- Almacenamiento seguro cifrado

**RF-CLI-007:** Consentimientos informados:
- Plantillas configurables por tratamiento
- Firma digital del paciente (biométrica en tablet o SMS OTP)
- Almacenamiento con timestamp y hash de integridad

**RF-CLI-008:** Evoluciones clínicas: registro de notas por visita con timestamp, autor y posibilidad de dictado de voz.

---

### MÓDULO 5: FACTURACIÓN Y COBROS — Sprint 5

**RF-BIL-001:** Generación automática de factura al completar una cita:
- Items derivados del tratamiento realizado
- Aplicación de seguros médicos (cálculo de copago)
- Descuentos configurables (empleados, referidos, convenios)
- Impuestos según legislación local
- Múltiples formas de pago en una transacción

**RF-BIL-002:** Formas de pago soportadas:
- Efectivo
- Tarjeta débito/crédito (integración PSP: Stripe / Wompi / MercadoPago)
- Transferencia bancaria
- Seguro médico (cobro directo a aseguradora)
- Planes de pago/cuotas
- Crédito de la clínica
- Combinación de múltiples formas

**RF-BIL-003:** Planes de pago:
- Configuración de cuotas (número, frecuencia, tasa de interés)
- Cobro automático en fecha pactada (token de tarjeta)
- Notificación anticipada de cobro
- Gestión de fallidos con reintentos

**RF-BIL-004:** Integración con seguros médicos:
- Registro de pólizas y coberturas por tipo de tratamiento
- Cálculo automático de copago del paciente
- Generación de reclamación a aseguradora
- Seguimiento de respuesta y pago de aseguradora
- Conciliación automática de pagos de seguro

**RF-BIL-005 (AI):** AI Agent de Cobranza:
- Monitoreo continuo de facturas vencidas
- Envío automático de recordatorios escalonados:
  - D+1: Recordatorio amigable
  - D+7: Segunda notificación con link de pago
  - D+14: Tercer aviso con urgencia
  - D+21: Notificación de gestión de cobro
- Negociación de planes de pago vía chat
- Score de probabilidad de pago por paciente
- Escalación automática a humano para montos altos

**RF-BIL-006:** Reportes financieros:
- Ingresos por período, odontólogo, tratamiento, sede
- Aging de cartera (0-30, 31-60, 61-90, >90 días)
- Proyección de ingresos basada en citas agendadas
- Comisiones por odontólogo
- Cierre de caja diario
- Conciliación bancaria semiautomática

**RF-BIL-007:** Facturación electrónica:
- Integración con sistema de facturación electrónica local (DIAN Colombia, SAT México, etc.)
- Generación de comprobantes electrónicos automática
- Envío al correo del paciente

---

### MÓDULO 6: INVENTARIO Y PROVEEDORES — Sprint 6

**RF-INV-001:** Gestión de inventario con:
- Catálogo de productos/insumos con código, nombre, categoría, unidad
- Stock mínimo y máximo configurables
- Múltiples ubicaciones de almacenamiento por sede
- Lotes y fechas de vencimiento
- Código de barras / QR para entrada/salida

**RF-INV-002:** Movimientos de inventario:
- Entrada por compra (vinculada a orden de compra)
- Salida por uso en tratamiento (automática al completar cita con tratamientos que consumen insumos)
- Ajustes de inventario con motivo y responsable
- Traslados entre sedes
- Devoluciones a proveedor

**RF-INV-003 (AI):** AI Agent de Inventario:
- Predicción de consumo basada en histórico de citas y tratamientos agendados
- Generación automática de órdenes de compra al alcanzar stock mínimo
- Optimización de cantidades de pedido (EOQ)
- Detección de próximos a vencer y sugerencia de uso prioritario
- Comparación automática de precios entre proveedores

**RF-INV-004:** Gestión de proveedores:
- Catálogo de proveedores con contactos, condiciones comerciales
- Órdenes de compra con aprobación configurable por monto
- Recepción de mercancía con verificación
- Evaluación de proveedores (precio, tiempo entrega, calidad)

**RF-INV-005:** Alertas automáticas:
- Stock bajo o agotado (multicanal: email, app, WhatsApp)
- Productos próximos a vencer (30 días)
- Órdenes de compra pendientes de aprobación
- Proveedores con deuda vencida

---

### MÓDULO 7: MARKETING Y RETENCIÓN (CRM) — Sprint 7

**RF-MKT-001:** CRM de pacientes con:
- Segmentación dinámica por múltiples criterios
- Historial completo de interacciones
- Scoring automático de valor, riesgo de churn y potencial
- Etiquetas y categorías personalizables

**RF-MKT-002 (AI):** AI Agent de Marketing:
- Identificación automática de pacientes inactivos (sin visita en X meses)
- Campañas de reactivación personalizadas
- Felicitaciones de cumpleaños con oferta (automatizado)
- Recordatorio de tratamientos pendientes del plan
- Sugerencias de next best offer basadas en historial
- A/B testing automático de mensajes

**RF-MKT-003:** Gestión de campañas:
- Creación de campañas con segmento objetivo, canal, mensaje, horario
- Canales: Email (SMTP/SendGrid), SMS, WhatsApp Business API, Push notification
- Métricas: enviados, entregados, abiertos, clics, conversiones
- Opt-out automático respetando preferencias

**RF-MKT-004:** Programa de referidos:
- Generación de código de referido único por paciente
- Tracking de referidos y conversiones
- Asignación automática de beneficio al referidor al primer pago del referido

**RF-MKT-005:** Gestión de reseñas:
- Solicitud automática de reseña post-cita (Google, Facebook)
- Solo enviar a pacientes con rating interno ≥4
- Alertas de reseñas negativas para respuesta inmediata

**RF-MKT-006:** NPS y encuestas de satisfacción:
- Encuesta automática post-cita vía WhatsApp/SMS
- Dashboard de NPS en tiempo real
- Detractores identificados automáticamente y notificación al gerente

---

### MÓDULO 8: ANALYTICS Y REPORTES — Sprint 8

**RF-ANL-001:** Dashboard ejecutivo con KPIs en tiempo real:
- Ingresos del día/semana/mes con comparativa
- Citas completadas vs canceladas vs no-show
- Tasa de ocupación de sillas
- Nuevos pacientes vs recurrentes
- Top tratamientos por ingreso
- Pacientes en sala de espera

**RF-ANL-002:** Reportes operativos:
- Productividad por odontólogo
- Rendimiento por sede
- Análisis de tratamientos más rentables
- Análisis de cancelaciones y causas
- Eficiencia del proceso de cobros

**RF-ANL-003 (AI):** AI Agent de Analytics:
- Generación de reportes en lenguaje natural ("¿cuál fue mi ingreso del mes pasado comparado con el anterior?")
- Detección automática de anomalías y alertas
- Predicciones de ingresos futuros
- Identificación de oportunidades de mejora
- Recomendaciones estratégicas semanales por email

**RF-ANL-004:** Exportación de datos:
- PDF, Excel, CSV
- Integración con Google Sheets / Power BI
- API de datos para BI externo

---

### MÓDULO 9: COMUNICACIONES Y NOTIFICACIONES — Sprint 9

**RF-COM-001:** Hub central de comunicaciones con historial completo por paciente.

**RF-COM-002:** Canales soportados:
- WhatsApp Business API (mensajes template + sesión)
- SMS (Twilio / AWS SNS)
- Email (SendGrid / AWS SES)
- Push notifications (FCM/APNs via portal paciente)
- Llamadas de voz automatizadas (Twilio Voice + AI)

**RF-COM-003:** Plantillas de comunicación configurables por la clínica con variables dinámicas: {{patient_name}}, {{appointment_date}}, {{dentist_name}}, {{clinic_name}}, etc.

**RF-COM-004:** Bandeja de entrada unificada (inbox):
- Todos los mensajes entrantes en un solo lugar
- Asignación a recepcionista/agente
- Estados: nuevo, en atención, resuelto
- Notas internas
- Historial de la conversación en contexto

**RF-COM-005:** Chatbot configurable:
- Árbol de decisión base + AI para conversaciones libres
- Transferencia a humano con contexto
- Fuera de horario: respuesta automática + agendamiento

---

### MÓDULO 10: CONFIGURACIÓN Y ADMINISTRACIÓN — Sprint 10

**RF-ADM-001:** Panel de administración del sistema (superadmin) para:
- Gestión de tenants (clínicas)
- Monitoreo de uso y consumo
- Gestión de planes y suscripciones
- Soporte técnico

**RF-ADM-002:** Panel de administración de clínica para:
- Configuración completa del sistema
- Gestión de usuarios y roles
- Configuración de integraciones
- Logs de auditoría

**RF-ADM-003:** Gestión de suscripciones y pagos (Stripe Billing):
- Selección y cambio de plan
- Historial de pagos
- Facturas del servicio SaaS
- Métricas de uso en tiempo real

---

## 7. REQUERIMIENTOS NO FUNCIONALES

### 7.1 Rendimiento

```
RNF-PERF-001: Tiempo de respuesta de endpoints < 200ms para p95
RNF-PERF-002: Tiempo de respuesta de búsquedas < 500ms para p99
RNF-PERF-003: El sistema debe soportar 1,000 requests/segundo por tenant PRO
RNF-PERF-004: Operaciones de AI Agent < 3 segundos para p95
RNF-PERF-005: Carga inicial del dashboard < 2 segundos
RNF-PERF-006: Sincronización de agenda en tiempo real < 500ms (WebSocket)
```

### 7.2 Disponibilidad y Resiliencia

```
RNF-AVL-001: SLA 99.9% uptime para plan PRO (< 8.7h downtime/año)
RNF-AVL-002: SLA 99.99% uptime para plan ENTERPRISE (< 52min/año)
RNF-AVL-003: Zero downtime deployments (blue-green)
RNF-AVL-004: Recuperación ante fallos < 4 horas (RTO)
RNF-AVL-005: Pérdida máxima de datos < 1 hora (RPO)
RNF-AVL-006: Circuit breakers en todas las integraciones externas
RNF-AVL-007: Backups automáticos de PostgreSQL cada hora, retenidos 30 días
RNF-AVL-008: Modo offline para funciones críticas (historia clínica lectura)
```

### 7.3 Seguridad

```
RNF-SEC-001: Todos los datos en tránsito cifrados con TLS 1.3
RNF-SEC-002: Datos sensibles en reposo cifrados (AES-256)
RNF-SEC-003: JWE con RS256 para tokens de sesión en Secure HttpOnly Cookies
RNF-SEC-004: 2FA obligatorio para roles ADMIN y OWNER
RNF-SEC-005: Rate limiting por IP y por usuario
RNF-SEC-006: OWASP Top 10 mitigado y documentado
RNF-SEC-007: Audit log de todas las acciones sensibles (HIPAA-like)
RNF-SEC-008: Segregación total de datos entre tenants (RLS)
RNF-SEC-009: Pen testing anual
RNF-SEC-010: GDPR/Ley 1581 compliance (derecho al olvido, portabilidad)
RNF-SEC-011: Sesiones con refresh token rotation
RNF-SEC-012: IP allowlist configurable por tenant ENTERPRISE
```

### 7.4 Escalabilidad

```
RNF-SCA-001: Arquitectura stateless para escalar horizontalmente
RNF-SCA-002: Read replicas de PostgreSQL para queries de reportes
RNF-SCA-003: Sharding de datos por clínica si supera 10M registros
RNF-SCA-004: CDN para assets estáticos e imágenes
RNF-SCA-005: Auto-scaling basado en CPU/memoria
```

### 7.5 Mantenibilidad

```
RNF-MNT-001: Cobertura de tests >= 80% en domain layer
RNF-MNT-002: Cobertura de tests >= 70% en application layer
RNF-MNT-003: Documentación automática de API (Swagger/OpenAPI 3.1)
RNF-MNT-004: Todos los logs estructurados con correlation_id, tenant_id
RNF-MNT-005: Métricas de negocio y técnicas en Prometheus
RNF-MNT-006: Feature flags para despliegue gradual
RNF-MNT-007: Changelog versionado semánticamente
```

### 7.6 Cumplimiento Normativo

```
RNF-COMP-001: Cumplimiento Ley 1581 (habeas data Colombia) / GDPR
RNF-COMP-002: Cumplimiento normativas de historia clínica electrónica local
RNF-COMP-003: Trazabilidad completa de cambios en historia clínica
RNF-COMP-004: Retención de datos clínicos según ley (mínimo 5 años post-alta)
RNF-COMP-005: Exportación de historia clínica en formato estándar (HL7/PDF)
RNF-COMP-006: Consentimiento explícito y auditado para comunicaciones
```

---

## 8. AI AGENTS — DEFINICIÓN Y ARQUITECTURA

### 8.1 Arquitectura de AI Agents

```go
// Cada AI Agent sigue el patrón: Perceive → Plan → Act → Reflect

type AIAgent interface {
    Name()        string
    Perceive(ctx context.Context, event AgentEvent) (Perception, error)
    Plan(ctx context.Context, perception Perception) ([]Action, error)
    Execute(ctx context.Context, actions []Action) ([]ActionResult, error)
    Reflect(ctx context.Context, results []ActionResult) error
}

type AgentOrchestrator struct {
    agents        map[string]AIAgent
    eventBus      watermill.Publisher
    llmClient     LLMClient
    toolRegistry  ToolRegistry        // funciones que el LLM puede llamar
    memoryStore   VectorStore         // embeddings para contexto
}
```

### 8.2 AI Agent 1: SchedulerBot (Agendamiento 24/7)

```
NOMBRE: SchedulerBot
TRIGGER: Mensaje entrante en WhatsApp/SMS/Web Widget
OBJETIVO: Agendar, confirmar, cancelar y reagendar citas autónomamente

HERRAMIENTAS (Tool Calls LLM):
  - get_available_slots(dentist_id?, treatment_id?, date_range)
  - book_appointment(patient_id, slot_id, treatment_id, notes)
  - cancel_appointment(appointment_id, reason)
  - reschedule_appointment(appointment_id, new_slot_id)
  - get_patient_info(phone_number)
  - create_patient(name, phone, email?)
  - get_waitlist_position(treatment_id)
  - send_confirmation(appointment_id)

FLUJO:
  1. Paciente envía mensaje
  2. LLM identifica intención (agendar/cancelar/info/emergencia)
  3. Si agendar: solicita tratamiento → consulta slots → ofrece opciones
  4. Paciente selecciona → crea cita → confirma → envía recordatorios
  5. Si no puede resolver → escala con contexto completo

FALLBACK:
  - Horario no hábil: responde, agenda y notifica staff al abrir
  - Petición imposible: explica y ofrece alternativa
  - Error técnico: responde "en un momento te atendemos" y alerta staff

LÍMITES:
  - No puede aplicar descuentos > configurado
  - No puede confirmar tratamientos no registrados
  - Escalación obligatoria para emergencias médicas
```

### 8.3 AI Agent 2: CollectorBot (Cobranza)

```
NOMBRE: CollectorBot
TRIGGER: Cron job diario 9:00 AM + eventos de factura vencida
OBJETIVO: Maximizar recuperación de cartera vencida con mínima fricción

HERRAMIENTAS:
  - get_overdue_invoices(clinic_id, min_days_overdue?)
  - get_patient_payment_history(patient_id)
  - send_payment_reminder(invoice_id, channel, template, urgency_level)
  - create_payment_plan(invoice_id, installments, start_date)
  - apply_partial_payment(invoice_id, amount, payment_method)
  - flag_for_human_follow_up(invoice_id, reason)
  - generate_payment_link(invoice_id)

ESTRATEGIA ESCALONADA:
  Día 1-3:   Tono amigable. "¿Olvidaste pagar? Aquí tu link"
  Día 4-7:   Tono formal. Mención del monto y fecha
  Día 8-14:  Urgente. Opciones de plan de pago
  Día 15-21: Pre-cobro externo. Última oportunidad
  Día 22+:   Escalar a humano para negociación o gestión externa

PERSONALIZACIÓN:
  - Analiza historial: ¿ha pagado tarde antes? ¿tiene plan de pago activo?
  - Ajusta tono según PLTV del paciente (más flexible con pacientes valiosos)
  - Elige canal según historial de respuesta del paciente
  - Propone plan de pago automáticamente basado en deuda y capacidad histórica

MÉTRICAS:
  - Tasa de recuperación por canal y template
  - Días promedio de resolución
  - Tasa de escalación a humano
```

### 8.4 AI Agent 3: InventoryBot (Gestión de Inventario)

```
NOMBRE: InventoryBot  
TRIGGER: Cambio de stock + Cron diario + Lectura de agenda semanal
OBJETIVO: Garantizar stock sin interrupciones minimizando capital inmovilizado

HERRAMIENTAS:
  - get_current_stock(clinic_id, product_id?)
  - get_upcoming_appointments(clinic_id, days=14)
  - estimate_consumption(treatment_ids[], product_id)
  - create_purchase_order(supplier_id, items[], urgency)
  - get_supplier_quotes(product_id, quantity)
  - compare_suppliers(product_id)
  - alert_expiring_products(days=30)
  - suggest_stock_redistribution(from_branch, to_branch, product_id)

LÓGICA:
  1. Diariamente: Proyecta consumo de próximos 14 días basado en citas agendadas
  2. Calcula: stock_actual - consumo_proyectado = stock_resultante
  3. Si stock_resultante < stock_mínimo_seguridad: genera PO automática
  4. Optimización EOQ: calcula cantidad óptima de pedido
  5. Selecciona proveedor: precio × fiabilidad_entrega (scoring histórico)
  6. PO > umbral configurado: requiere aprobación humana

ALERTAS:
  - Crítico (stockout <48h): WhatsApp inmediato al gerente
  - Bajo (< stock mínimo): Email diario
  - Vencimiento próximo: Email semanal con lista
```

### 8.5 AI Agent 4: DiagnosticAssist (Asistencia Clínica)

```
NOMBRE: DiagnosticAssist
TRIGGER: Apertura de historia clínica + Upload de radiografía
OBJETIVO: Asistir al odontólogo con información contextual y análisis

HERRAMIENTAS:
  - get_patient_history(patient_id)
  - analyze_xray(image_id)           ← Visión computacional
  - check_drug_interactions(medications[])
  - get_treatment_protocols(diagnosis)
  - suggest_complementary_treatments(current_diagnosis, patient_history)
  - generate_clinical_note(voice_transcript)
  - search_clinical_knowledge(query)  ← RAG sobre guías clínicas

CAPACIDADES:
  - Análisis radiográfico: detección asistida de caries, periapical, cálculo
    (NOTA LEGAL: siempre con disclaimer "Resultado preliminar, validar con profesional")
  - Resumen de historial relevante al contexto actual
  - Alertas de alergias al prescribir medicamentos
  - Sugerencias de tratamientos basadas en diagnóstico actual + evidencia
  - Transcripción y estructuración de notas por voz

DISCLAIMER OBLIGATORIO:
  Toda salida de análisis de imagen lleva: "Este análisis es una herramienta 
  de apoyo. El diagnóstico final es responsabilidad exclusiva del profesional 
  odontológico tratante."
```

### 8.6 AI Agent 5: MarketingBot (Retención y CRM)

```
NOMBRE: MarketingBot
TRIGGER: Cron semanal + Eventos de paciente (cumpleaños, fin de plan, inactividad)
OBJETIVO: Maximizar retención y valor del ciclo de vida del paciente

HERRAMIENTAS:
  - get_at_risk_patients(clinic_id, days_inactive=90)
  - get_pending_treatment_plans(patient_id)
  - send_personalized_campaign(patient_ids[], message_template, channel)
  - get_patient_birthday_today(clinic_id)
  - create_referral_offer(patient_id)
  - generate_reactivation_message(patient_id, context)  ← LLM personalizado
  - get_campaign_performance(campaign_id)

CAMPAÑAS AUTOMÁTICAS:
  Cumpleaños:      Mensaje el día, oferta de revisión gratuita
  Inactivo 90d:    "Te extrañamos" con oferta de valoración
  Inactivo 180d:   Campaña con descuento + urgencia (cupos limitados)
  Plan pendiente:  Recordatorio de tratamiento incompleto con consecuencias
  Post-tratamiento: Seguimiento a 1 semana y 1 mes
  Aniversario:     X años siendo paciente, regalo sorpresa
  
PERSONALIZACIÓN LLM:
  - Genera mensajes únicos por paciente (nombre, historial, tratamiento)
  - Tono adaptado al perfil del paciente
  - Multilingüe (español, inglés)
```

### 8.7 AI Agent 6: AnalyticsBot (Inteligencia de Negocio)

```
NOMBRE: AnalyticsBot
TRIGGER: Consulta en lenguaje natural + Cron semanal (informe)
OBJETIVO: Democratizar el acceso a insights de negocio

HERRAMIENTAS:
  - query_metrics(metric_name, date_range, filters)
  - generate_forecast(metric, periods)
  - detect_anomalies(metric, date_range)
  - compare_periods(metric, period1, period2)
  - get_top_performers(dimension, metric, limit, date_range)
  - generate_chart_data(chart_type, data)
  - export_report(format, sections[])

CAPACIDADES TEXT-TO-SQL:
  - Traduce consultas en lenguaje natural a SQL seguro
  - Solo SELECT, siempre filtrado por clinic_id (RLS adicional a nivel app)
  - Validación de queries antes de ejecutar
  - Responde en lenguaje natural con datos y visualizaciones

INFORME SEMANAL AUTOMÁTICO (cada lunes 8am):
  - Resumen de la semana vs semana anterior
  - Top 3 logros y top 3 áreas de mejora
  - Alertas de KPIs fuera de rango
  - Recomendaciones accionables
  - Enviado por email al propietario/gerente
```

---

## 9. PROCESOS DE NEGOCIO DETALLADOS

### PB-001: Proceso de Atención Completo (End-to-End)

```
ACTORES: Paciente, Recepcionista, Odontólogo, Sistema, AI Agents

TRIGGER: Paciente solicita cita

FLUJO PRINCIPAL:
──────────────────────────────────────────────────────────────
FASE 1: SOLICITUD DE CITA
──────────────────────────────────────────────────────────────
  [Paciente] → Contacta por WhatsApp/Web/Llamada/Presencial
  
  SI canal digital:
    [SchedulerBot] → Identifica paciente (por teléfono o nuevo registro)
    [SchedulerBot] → Consulta motivo / tratamiento deseado
    [SchedulerBot] → Ofrece 3 opciones de slot disponible
    [Paciente]     → Selecciona opción
    [Sistema]      → Crea cita (status: SCHEDULED)
    [Sistema]      → Emite evento: appointment.scheduled
    [Sistema]      → Envía confirmación por WhatsApp con detalles
    
  SI canal telefónico/presencial:
    [Recepcionista] → Busca/crea paciente en sistema
    [Recepcionista] → Selecciona slot en agenda visual
    [Recepcionista] → Crea cita (status: SCHEDULED)
    [Sistema]       → Emite evento: appointment.scheduled
    [Sistema]       → Envía confirmación automática

──────────────────────────────────────────────────────────────
FASE 2: SECUENCIA DE RECORDATORIOS
──────────────────────────────────────────────────────────────
  T-72h: [Sistema/Cron] → Envía recordatorio inicial (WhatsApp/Email)
  T-24h: [Sistema/Cron] → Envía confirmación requerida con botones
    SI confirma: [Sistema] → status = CONFIRMED, cesa recordatorios adicionales
    SI cancela:  [Sistema] → status = CANCELLED, activa lista de espera
    SI reagenda: [SchedulerBot] → gestiona reagendamiento
    SI no responde:
  T-2h:  [Sistema/Cron] → Envía recordatorio final por SMS
  T-4h sin confirmar: [Sistema] → Llamada automática de voz (AI)

──────────────────────────────────────────────────────────────
FASE 3: CHECK-IN Y ATENCIÓN
──────────────────────────────────────────────────────────────
  [Paciente] → Llega a clínica (o check-in digital con QR)
  [Sistema]  → status = CHECKED_IN, notifica a odontólogo
  [Sistema]  → Calcula tiempo de espera y notifica al paciente
  
  [Recepcionista] → Verifica identidad, actualiza datos si es necesario
  [Sistema] → Muestra alertas: saldo pendiente, documentos por firmar
  
  [Odontólogo] → Abre historia clínica en sistema
  [DiagnosticAssist] → Carga resumen de historial relevante, alertas de alergias
  [Sistema] → status = IN_PROGRESS, registra hora de inicio
  
  [Odontólogo] → Realiza diagnóstico y registro en odontograma digital
  SI radiografía:
    [Odontólogo] → Sube imagen al sistema
    [DiagnosticAssist] → Analiza imagen y entrega reporte preliminar
    [Odontólogo] → Revisa y valida/corrige análisis AI
  
  [Odontólogo] → Registra tratamiento realizado en historia
  [Odontólogo] → Actualiza plan de tratamiento
  [DiagnosticAssist] → Sugiere tratamientos complementarios
  [Odontólogo] → Prescribe si aplica (verificación automática de alergias)
  
──────────────────────────────────────────────────────────────
FASE 4: CIERRE CLÍNICO
──────────────────────────────────────────────────────────────
  [Odontólogo] → Marca cita como COMPLETED en sistema
  [Sistema] → Emite evento: appointment.completed
  [Sistema] → Genera borrador de factura automáticamente
  [Sistema] → Si hay plan de tratamiento activo: propone próxima cita
  [DiagnosticAssist] → Genera notas de evolución (si dictado de voz)

──────────────────────────────────────────────────────────────
FASE 5: FACTURACIÓN Y COBRO
──────────────────────────────────────────────────────────────
  [Recepcionista/Sistema] → Revisa y confirma factura generada
  [Sistema] → Calcula coberturas de seguro si aplica
  [Sistema] → Calcula copago del paciente
  [Recepcionista] → Presenta cuenta al paciente
  [Paciente] → Selecciona forma de pago
  
  SI pago completo inmediato:
    [Sistema] → Registra pago, invoice.status = PAID
    [Sistema] → Emite comprobante digital al email/WhatsApp
    
  SI plan de pago:
    [Sistema] → Crea plan de pago con cuotas
    [Sistema] → Cobra primer cuota
    [Sistema] → Programa cobros automáticos futuros
    
  SI seguro cubre todo:
    [Sistema] → Genera reclamación a aseguradora
    [Sistema] → invoice.status = PENDING_INSURANCE

──────────────────────────────────────────────────────────────
FASE 6: POST-ATENCIÓN
──────────────────────────────────────────────────────────────
  T+1h:  [Sistema/Cron] → Envía encuesta de satisfacción (NPS)
  T+24h: [Sistema/Cron] → Instrucciones post-tratamiento personalizadas
  T+7d:  [Sistema/Cron] → Seguimiento de tratamiento (si aplica)
  
  [MarketingBot] → Actualiza PLTV y scoring del paciente
  [MarketingBot] → Si plan de tratamiento incompleto: agenda próxima cita
  [AnalyticsBot] → Actualiza métricas del día

──────────────────────────────────────────────────────────────
EXCEPCIONES:
  No-show: T+N minutos sin check-in → status = NO_SHOW
           → Aplicar penalización según política
           → Liberar slot y activar lista de espera
           → [CollectorBot] activa si hay penalización
           
  Emergencia: Flag especial en cita → Prioridad máxima en agenda
              → Notificación inmediata a odontólogo disponible
              → Registro de urgencia en historia clínica

EVENTOS DE DOMINIO EMITIDOS:
  appointment.scheduled
  appointment.confirmed  
  appointment.checked_in
  appointment.started
  appointment.completed
  appointment.cancelled
  appointment.no_show
  invoice.created
  invoice.paid
  clinical_record.updated
  patient.satisfaction_recorded
```

### PB-002: Proceso de Onboarding de Nueva Clínica

```
ACTORES: Propietario/Gerente, Sistema, Soporte DentalOS

TRIGGER: Registro en landing page o referido

DURACIÓN OBJETIVO: < 15 minutos para configuración básica operativa

FASE 1: REGISTRO (2 min)
  [Propietario] → Ingresa email, nombre, nombre clínica, país, teléfono
  [Sistema] → Crea tenant con plan FREE
  [Sistema] → Envía email de verificación
  [Sistema] → Emite evento: tenant.created

FASE 2: WIZARD DE CONFIGURACIÓN (10 min)
  Paso 1: Datos legales de la clínica (NIT, razón social, dirección)
  Paso 2: Configuración de sede principal (nombre, dirección, teléfono)
  Paso 3: Horarios de atención (L-V, sábados, festivos)
  Paso 4: Sillas/boxes (nombre, equipo)
  Paso 5: Primer odontólogo (puede ser el mismo propietario)
  Paso 6: Servicios y tarifas (puede importar desde plantilla)
  Paso 7: Integración WhatsApp Business (QR scan o API key)
  Paso 8: Política de cancelación y no-show

FASE 3: DATOS INICIALES (3 min)
  [Sistema] → Ofrece importar pacientes desde Excel (plantilla)
  [Sistema] → Carga catálogo de servicios estándar por especialidad
  [Sistema] → Configura mensajes de bienvenida por defecto

FASE 4: ACTIVACIÓN
  [Sistema] → Activa cuenta, genera primera agenda
  [Sistema] → Envía guía de inicio rápido
  [Sistema] → Agenda llamada de onboarding con CS (plan pago)
  [Sistema] → Activa trial de 14 días del plan PRO

EVENTOS:
  tenant.created → clinic.setup.started → clinic.setup.completed
  → onboarding.welcome_sequence.started
```

### PB-003: Proceso de Gestión de Deuda y Cobranza

```
ACTORES: CollectorBot, Gerente Clínica, Paciente, Área Contable

TRIGGER: Cron 9:00 AM diario + Evento invoice.overdue

FLUJO:
  [Sistema] → Consulta facturas vencidas por antigüedad
  [CollectorBot] → Analiza cada factura:
    - PLTV del paciente (ajusta agresividad)
    - Historial de pago (¿paga tarde habitualmente?)
    - Monto (>500 USD → escalar a humano más temprano)
    - Actividad reciente (¿vino a cita esta semana?)
    
  [CollectorBot] → Para cada factura según días de mora:
  
  GRUPO 1 (1-7 días):
    → Canal: WhatsApp primero, email como backup
    → Mensaje: amigable, recordatorio, link de pago
    → Ofrecer: pago inmediato o plan de cuotas
    
  GRUPO 2 (8-21 días):
    → Canal: WhatsApp + SMS
    → Mensaje: formal, menciona monto exacto
    → Ofrecer: plan de pago como alternativa principal
    → Si responde: [CollectorBot] negocia automáticamente
    
  GRUPO 3 (22-45 días):
    → Canal: Todos los canales
    → Mensaje: urgente, menciona consecuencias
    → Escalar a humano si no responde en 48h
    
  GRUPO 4 (>45 días):
    → [Sistema] → Flag: requiere gestión humana
    → [Sistema] → Notifica gerente con dossier completo
    → [Sistema] → Bloquea agendamiento de nuevas citas (configurable)
    → Considerar agencia externa de cobro

EXCEPCIONES:
  - Paciente disputa el cobro: escalar inmediatamente a humano
  - Paciente solicita plan de pago: [CollectorBot] gestiona hasta 6 cuotas
  - Fuerza mayor documentada: [Gerente] puede congelar cobro

MÉTRICAS:
  - Tasa de respuesta por canal
  - Días promedio de resolución
  - Monto recuperado por campaña
  - Tasa de planes de pago cumplidos
```

### PB-004: Proceso de Gestión de Inventario

```
ACTORES: InventoryBot, Gerente, Proveedor, Personal Clínico

TRIGGER: Movimiento de stock + Cron diario 7:00 AM

FLUJO DIARIO:
  [InventoryBot] → 7:00 AM: Análisis completo de stock
  [InventoryBot] → Proyecta consumo próximos 14 días (citas agendadas × insumos por tratamiento)
  [InventoryBot] → Identifica brechas: stock_actual < stock_proyectado + stock_seguridad
  
  PARA CADA BRECHA:
    [InventoryBot] → Calcula cantidad óptima (EOQ)
    [InventoryBot] → Consulta precios de proveedores habilitados
    [InventoryBot] → Genera Orden de Compra borrador
    
    SI monto < umbral_auto (configurable, ej. $200 USD):
      → Crea OC automáticamente y notifica al gerente
    SI monto >= umbral_auto:
      → Notifica gerente para aprobación
      → Gerente aprueba/modifica/rechaza desde app
      
  [Sistema] → Envía OC al proveedor (email PDF o API si disponible)
  [Sistema] → Registra OC como pendiente de recepción

RECEPCIÓN DE MERCANCÍA:
  [Personal] → Escanea productos recibidos (código de barras)
  [Sistema] → Verifica vs OC: cantidades, referencias
  [Sistema] → Actualiza stock automáticamente
  [Sistema] → Registra número de lote y fecha de vencimiento
  [Sistema] → Alerta discrepancias entre OC y recepción

CONSUMO POR TRATAMIENTO:
  [Sistema] → Al completar cita: descuenta automáticamente insumos estándar del tratamiento
  [Personal] → Puede ajustar manualmente consumo real vs estándar
  [Sistema] → Aprende de ajustes para mejorar predicciones

ALERTAS:
  Stock crítico (<24h): WhatsApp gerente + canal de equipo inmediatamente
  Stock bajo:           Email diario con lista
  Próximo a vencer:     Email semanal con lista y sugerencia de uso prioritario
  OC atrasada:          Alert si proveedor no confirma entrega a tiempo
```

### PB-005: Proceso de Marketing y Retención

```
ACTORES: MarketingBot, Gerente Marketing, Paciente

TRIGGERS:
  - Cron semanal domingo 10:00 PM (prepara campañas semana siguiente)
  - Evento appointment.completed
  - Evento patient.inactive_detected
  - Evento patient.birthday
  - Evento treatment_plan.phase.completed

SEGMENTACIÓN AUTOMÁTICA SEMANAL:
  [MarketingBot] → Clasifica todos los pacientes:
    A: VIP (PLTV > umbral, recurrentes, NPS ≥ 9)
    B: Activos (última visita < 3 meses)
    C: En riesgo (última visita 3-6 meses)
    D: Inactivos (última visita > 6 meses)
    E: Perdidos (> 12 meses, sin respuesta a 2+ campañas)
    
  [MarketingBot] → Para cada segmento: asigna campaña adecuada
  [MarketingBot] → Genera mensajes personalizados con LLM
  [MarketingBot] → Programa envío en horario óptimo por canal

CAMPAÑA CUMPLEAÑOS (automática):
  D-3: WhatsApp: "Tu cita de valoración cumpleañera está disponible"
  D=0: WhatsApp + Email: Mensaje de cumpleaños + oferta
  D+3: Si no respondió: recordatorio suave

CAMPAÑA REACTIVACIÓN:
  Día 1: "Te echamos de menos" — tono cálido, sin presión
  Día 7: Beneficio concreto + urgencia leve
  Día 14: "Última vez que te contactamos" + oferta especial
  SI conversión: Agradecimiento + facilitar agendamiento
  SI no convierte: Pasa a campaña de recuperación trimestral

POST-CITA:
  T+1h:   Encuesta NPS
  T+24h:  Cuidados post-tratamiento personalizados
  T+7d:   "¿Cómo te has sentido?" + próxima cita sugerida
  T+30d:  Si plan incompleto: recordatorio con consecuencias clínicas

MÉTRICAS DE CAMPAÑA:
  - Open rate, click rate, conversion rate por canal y campaña
  - ROI por campaña
  - A/B test automático: [MarketingBot] compara 2 variantes de mensaje
    y duplica presupuesto a la ganadora
```

---

## 10. ACTORES DEL SISTEMA

### 10.1 Actores Humanos

```
┌─────────────────────────────────────────────────────────────────┐
│ ROL: SUPER_ADMIN                                                 │
│ Descripción: Empleado de DentalOS con acceso total al sistema    │
│ Permisos: Gestión de tenants, soporte técnico, facturación SaaS  │
│ Módulos: Panel de control global                                  │
└─────────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────────┐
│ ROL: CLINIC_OWNER                                                │
│ Descripción: Propietario/socio de la clínica                     │
│ Permisos: Acceso total a su tenant, configuración, reportes      │
│ Módulos: Todos                                                   │
│ Restricciones: No puede ver datos de otros tenants               │
└─────────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────────┐
│ ROL: CLINIC_ADMIN                                                │
│ Descripción: Gerente / administrador delegado                    │
│ Permisos: Todos excepto configuración de suscripción y billing   │
│ Módulos: Todos operativos + reportes + configuración parcial     │
└─────────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────────┐
│ ROL: DENTIST                                                     │
│ Descripción: Odontólogo tratante                                 │
│ Permisos: Su agenda, historia clínica de sus pacientes,          │
│           ver su propio rendimiento                              │
│ Restricciones: Solo ve pacientes asignados o de su sede          │
│                No accede a finanzas de otros odontólogos         │
│ Módulos: Agenda, Historia Clínica, Pacientes, Prescripciones     │
└─────────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────────┐
│ ROL: RECEPTIONIST                                                │
│ Descripción: Personal de recepción / front desk                  │
│ Permisos: Agenda (todos), pacientes básico, cobros, comunicación │
│ Restricciones: Sin acceso a historia clínica detallada           │
│                Sin acceso a reportes financieros                 │
│ Módulos: Agenda, Pacientes (básico), Cobros, Comunicaciones      │
└─────────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────────┐
│ ROL: DENTAL_ASSISTANT                                            │
│ Descripción: Asistente clínico dental                            │
│ Permisos: Historia clínica (lectura + asistencia), inventario    │
│ Módulos: Historia Clínica (solo asistencia), Inventario, Agenda  │
└─────────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────────┐
│ ROL: ACCOUNTANT                                                  │
│ Descripción: Contador/Financiero                                 │
│ Permisos: Lectura de todos los módulos financieros, exportación  │
│ Restricciones: Sin acceso a historia clínica                     │
│ Módulos: Facturación, Reportes Financieros, Proveedores          │
└─────────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────────┐
│ ROL: PATIENT (Portal de Paciente)                                │
│ Descripción: Paciente con acceso a su portal personal            │
│ Permisos: Solo sus propios datos                                 │
│ Módulos: Su historial básico, agendar citas, pagar facturas,     │
│          actualizar contacto                                     │
└─────────────────────────────────────────────────────────────────┘
```

### 10.2 Actores del Sistema (Automatizados)

| Actor | Tipo | Trigger | Módulos que afecta |
|---|---|---|---|
| SchedulerBot | AI Agent | Mensajes entrantes | Agenda, Pacientes, Notificaciones |
| CollectorBot | AI Agent | Cron + eventos | Facturación, Notificaciones |
| InventoryBot | AI Agent | Cron + stock | Inventario, Proveedores |
| DiagnosticAssist | AI Agent | Evento clínico | Historia Clínica |
| MarketingBot | AI Agent | Cron + eventos | CRM, Notificaciones |
| AnalyticsBot | AI Agent | Cron + consulta | Reportes, Todos |
| ReminderWorker | Cron Job | Tiempo | Agenda, Notificaciones |
| BillingWorker | Cron Job | Tiempo | Facturación |
| InvoiceGenerator | Event Handler | appointment.completed | Facturación |
| NotificationDispatcher | Event Handler | Múltiples eventos | Notificaciones |

---

## 11. SEGURIDAD: JWE, ROLES Y PERMISOS

### 11.1 Modelo de Autenticación

```go
// =============================================
// AUTENTICACIÓN: JWE con Secure HttpOnly Cookies
// =============================================

// Access Token: JWE cifrado (RS256 para firma + RSA-OAEP para cifrado)
// Expiración: 15 minutos
// Almacenamiento: Secure HttpOnly Cookie (SameSite=Strict)

// Refresh Token: JWE cifrado
// Expiración: 7 días (plan FREE) / 30 días (planes pagos)
// Almacenamiento: Secure HttpOnly Cookie separada
// Estrategia: Rotation en cada uso (RTR)

type JWTClaims struct {
    // Registered Claims
    Sub       string    `json:"sub"`       // user_id
    Iss       string    `json:"iss"`       // "dentalos"
    Aud       []string  `json:"aud"`       // ["api"]
    Exp       int64     `json:"exp"`
    Iat       int64     `json:"iat"`
    Jti       string    `json:"jti"`       // unique token ID (para revocación)
    
    // Custom Claims
    ClinicID  string    `json:"clinic_id"`
    BranchID  *string   `json:"branch_id,omitempty"`
    Role      string    `json:"role"`
    Permissions []string `json:"perms"`
    TenantPlan string   `json:"plan"`
    SessionID string    `json:"session_id"`
}

// Endpoints de Auth:
// POST /api/v1/auth/sign-in       → genera access + refresh token
// POST /api/v1/auth/refresh       → rota refresh token
// POST /api/v1/auth/sign-out      → revoca tokens en Redis
// POST /api/v1/auth/verify-2fa    → verifica TOTP
// POST /api/v1/auth/forgot-password
// POST /api/v1/auth/reset-password
```

### 11.2 Matriz de Permisos

```go
// Nomenclatura: {resource}:{action}
// Recursos: appointment, patient, clinical_record, invoice, 
//           inventory, user, report, clinic_config, ai_agent

var PermissionMatrix = map[string][]string{
    "SUPER_ADMIN": {"*:*"}, // all
    
    "CLINIC_OWNER": {
        "appointment:*", "patient:*", "clinical_record:*",
        "invoice:*", "inventory:*", "user:*", "report:*",
        "clinic_config:*", "ai_agent:configure",
        "marketing:*", "analytics:*",
    },
    
    "CLINIC_ADMIN": {
        "appointment:*", "patient:*", "clinical_record:read",
        "invoice:*", "inventory:*", "user:read", "user:update",
        "report:*", "clinic_config:update",
        "marketing:*", "analytics:read",
    },
    
    "DENTIST": {
        "appointment:read", "appointment:update:own",
        "patient:read", "patient:update:clinical",
        "clinical_record:*:own_patients",
        "invoice:read:own_patients",
        "report:read:own",
        "prescription:*:own",
    },
    
    "RECEPTIONIST": {
        "appointment:*", "patient:read", "patient:create", "patient:update:contact",
        "invoice:read", "invoice:create", "invoice:update:payment",
        "communication:*",
        "waitlist:*",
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
    },
}
```

### 11.3 Row-Level Security (PostgreSQL)

```sql
-- =============================================
-- RLS POLICIES EJEMPLO: appointments
-- =============================================

ALTER TABLE appointments ENABLE ROW LEVEL SECURITY;

-- Política base: solo ver registros de tu clínica
CREATE POLICY tenant_isolation ON appointments
    USING (clinic_id = current_setting('app.clinic_id')::uuid);

-- Política dentista: solo sus citas
CREATE POLICY dentist_own_appointments ON appointments
    FOR ALL
    USING (
        current_setting('app.role') = 'DENTIST' 
        AND dentist_id = current_setting('app.user_id')::uuid
    );

-- Política recepcionista: todas las citas de su sede
CREATE POLICY receptionist_branch_appointments ON appointments
    FOR ALL
    USING (
        current_setting('app.role') IN ('RECEPTIONIST', 'CLINIC_ADMIN', 'CLINIC_OWNER')
        AND branch_id = current_setting('app.branch_id')::uuid
    );

-- Política paciente: solo sus propias citas
CREATE POLICY patient_own_appointments ON appointments
    FOR SELECT
    USING (
        current_setting('app.role') = 'PATIENT'
        AND patient_id = current_setting('app.user_id')::uuid
    );
    
-- Middleware Go que configura el contexto antes de cada query:
func SetRLSContext(db *pgx.Conn, claims JWTClaims) error {
    _, err := db.Exec(ctx, `
        SELECT 
            set_config('app.clinic_id', $1, true),
            set_config('app.user_id', $2, true),
            set_config('app.role', $3, true),
            set_config('app.branch_id', $4, true)
    `, claims.ClinicID, claims.Sub, claims.Role, claims.BranchID)
    return err
}
```

### 11.4 Rate Limiting

```go
// Configuración de Rate Limiting con Redis (Sliding Window)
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

## 12. ESTÁNDAR DE RESPUESTA DE ENDPOINTS

### 12.1 Estructura de Respuesta Unificada

```go
// =============================================
// RESPONSE ENVELOPE ESTÁNDAR
// =============================================

// Respuesta exitosa (200, 201)
type SuccessResponse struct {
    Success    bool            `json:"success"`          // siempre true
    Data       interface{}     `json:"data"`             // payload
    Meta       *Meta           `json:"meta,omitempty"`   // paginación, etc.
    RequestID  string          `json:"request_id"`
    Timestamp  time.Time       `json:"timestamp"`
}

// Respuesta de error
type ErrorResponse struct {
    Success    bool        `json:"success"`       // siempre false
    Error      ErrorDetail `json:"error"`
    RequestID  string      `json:"request_id"`
    Timestamp  time.Time   `json:"timestamp"`
}

type ErrorDetail struct {
    Code       string          `json:"code"`           // ERROR_CODE
    Message    string          `json:"message"`        // human-readable
    Details    []FieldError    `json:"details,omitempty"` // errores de validación
    TraceID    string          `json:"trace_id,omitempty"`
}

type FieldError struct {
    Field   string `json:"field"`
    Message string `json:"message"`
    Value   any    `json:"value,omitempty"`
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

### 12.2 Códigos de Error Estándar

```go
// Dominio de Errores
const (
    // Auth
    ErrAuthInvalidCredentials  = "AUTH_001"
    ErrAuthTokenExpired        = "AUTH_002"
    ErrAuthTokenInvalid        = "AUTH_003"
    ErrAuthInsufficientPerms   = "AUTH_004"
    ErrAuth2FARequired         = "AUTH_005"
    ErrAuthAccountLocked       = "AUTH_006"

    // Validación
    ErrValidationFailed        = "VAL_001"
    ErrValidationRequired      = "VAL_002"
    ErrValidationFormat        = "VAL_003"

    // Recursos
    ErrNotFound                = "RES_001"
    ErrConflict                = "RES_002"
    ErrGone                    = "RES_003"

    // Negocio
    ErrAppointmentConflict     = "BUS_001"
    ErrAppointmentCancelled    = "BUS_002"
    ErrPatientBlacklisted      = "BUS_003"
    ErrInvoicePaid             = "BUS_004"
    ErrInsufficientStock       = "BUS_005"
    ErrDentistUnavailable      = "BUS_006"
    ErrSlotAlreadyBooked       = "BUS_007"
    ErrPlanLimitReached        = "BUS_008"

    // Sistema
    ErrInternalServer          = "SYS_001"
    ErrServiceUnavailable      = "SYS_002"
    ErrRateLimit               = "SYS_003"
    ErrDatabaseError           = "SYS_004"
)
```

### 12.3 Ejemplos de Respuestas

```json
// ✅ GET /api/v1/appointments/123 — Éxito
{
  "success": true,
  "data": {
    "id": "01J8K2M...",
    "patient": {
      "id": "01J7K1...",
      "full_name": "María García López",
      "phone": "+573001234567"
    },
    "dentist": {
      "id": "01J6K0...",
      "full_name": "Dr. Carlos Rodríguez"
    },
    "scheduled_at": "2025-03-15T10:00:00-05:00",
    "duration_minutes": 45,
    "status": "CONFIRMED",
    "treatment": "Extracción dental simple",
    "chair_name": "Box 1"
  },
  "request_id": "req_01J8K3M...",
  "timestamp": "2025-03-14T08:23:45Z"
}

// ✅ GET /api/v1/patients?page=1&page_size=20 — Lista paginada
{
  "success": true,
  "data": [...],
  "meta": {
    "page": 1,
    "page_size": 20,
    "total": 347,
    "total_pages": 18,
    "has_next": true,
    "has_prev": false
  },
  "request_id": "req_...",
  "timestamp": "2025-03-14T08:23:45Z"
}

// ❌ POST /api/v1/appointments — Error de validación
{
  "success": false,
  "error": {
    "code": "VAL_001",
    "message": "Request validation failed",
    "details": [
      { "field": "scheduled_at", "message": "must be a future date" },
      { "field": "dentist_id", "message": "required field missing" }
    ]
  },
  "request_id": "req_...",
  "timestamp": "2025-03-14T08:23:45Z"
}

// ❌ POST /api/v1/appointments — Conflicto de negocio
{
  "success": false,
  "error": {
    "code": "BUS_007",
    "message": "The selected slot is no longer available",
    "details": [
      {
        "field": "scheduled_at",
        "message": "This slot was booked 2 minutes ago. Next available: 2025-03-15T11:00:00",
        "value": "2025-03-15T10:00:00"
      }
    ]
  },
  "request_id": "req_...",
  "timestamp": "2025-03-14T08:23:45Z"
}
```

### 12.4 HTTP Status Codes

```
200 OK          → GET exitoso, acción completada
201 Created     → POST exitoso, recurso creado
204 No Content  → DELETE exitoso
400 Bad Request → Error de validación (VAL_*)
401 Unauthorized→ Sin autenticación o token inválido
403 Forbidden   → Sin permisos suficientes
404 Not Found   → Recurso no existe
409 Conflict    → Conflicto de estado/negocio
422 Unprocessable→ Datos válidos pero lógica de negocio falla
429 Too Many Req→ Rate limit excedido
500 Internal    → Error no controlado
503 Unavailable → Servicio dependiente caído
```

---

## 13. ARQUITECTURA EDA CON WATERMILL

### 13.1 Configuración de Watermill

```go
// Broker: Redis Streams (producción) / GoChannel (testing)
// Patrón: Publish-Subscribe + Command Bus

// Topics con naming convention:
// Dominio de eventos: "dental.{bounded_context}.{aggregate}.{event}"
// Ejemplo: "dental.appointment.appointment.scheduled"

const Topics = struct {
    // Appointments
    AppointmentScheduled  string = "dental.appointment.appointment.scheduled"
    AppointmentConfirmed  string = "dental.appointment.appointment.confirmed"
    AppointmentCheckedIn  string = "dental.appointment.appointment.checked_in"
    AppointmentStarted    string = "dental.appointment.appointment.started"
    AppointmentCompleted  string = "dental.appointment.appointment.completed"
    AppointmentCancelled  string = "dental.appointment.appointment.cancelled"
    AppointmentNoShow     string = "dental.appointment.appointment.no_show"
    
    // Patients
    PatientCreated        string = "dental.patient.patient.created"
    PatientUpdated        string = "dental.patient.patient.updated"
    PatientInactive       string = "dental.patient.patient.inactive_detected"
    
    // Clinical
    ClinicalRecordUpdated string = "dental.clinical.record.updated"
    DiagnosisCreated      string = "dental.clinical.diagnosis.created"
    TreatmentCompleted    string = "dental.clinical.treatment.completed"
    
    // Billing
    InvoiceCreated        string = "dental.billing.invoice.created"
    InvoicePaid           string = "dental.billing.invoice.paid"
    InvoiceOverdue        string = "dental.billing.invoice.overdue"
    PaymentFailed         string = "dental.billing.payment.failed"
    
    // Inventory
    StockLow              string = "dental.inventory.stock.low_threshold"
    StockCritical         string = "dental.inventory.stock.critical"
    PurchaseOrderCreated  string = "dental.inventory.po.created"
    
    // Communications
    NotificationRequired  string = "dental.communication.notification.required"
    MessageReceived       string = "dental.communication.message.received"
    
    // AI Agents
    AIAgentTaskCreated    string = "dental.ai.task.created"
    AIAgentTaskCompleted  string = "dental.ai.task.completed"
}{}
```

### 13.2 Flujo de Eventos Principal

```
appointment.completed
    │
    ├──► InvoiceGenerator          → Crea factura borrador
    ├──► ReminderScheduler         → Cancela recordatorios pendientes
    ├──► ClinicalRecordFinalizer   → Valida integridad del registro
    ├──► PatientActivityUpdater    → Actualiza último contacto, PLTV
    ├──► InventoryConsumer         → Descuenta insumos usados
    ├──► MarketingBot (trigger)    → Programa follow-up y encuesta NPS
    └──► AnalyticsBot (update)     → Actualiza métricas en tiempo real

invoice.overdue
    │
    ├──► CollectorBot              → Inicia secuencia de cobranza
    └──► PatientRiskUpdater        → Incrementa score de riesgo

appointment.no_show
    │
    ├──► WaitlistActivator         → Notifica a pacientes en lista de espera
    ├──► NoShowPenaltyApplier      → Aplica cargo según política
    └──► PatientRiskUpdater        → Registra no-show en perfil

patient.created
    │
    ├──► WelcomeSequenceStarter    → Inicia secuencia de bienvenida
    └──► MarketingBot              → Crea perfil en CRM
```

### 13.3 Manejo de Errores y Retry

```go
// Dead Letter Queue para eventos fallidos
// Retry exponencial: 1s, 5s, 30s, 5min, 30min (max 5 intentos)
// After max retries: move to DLQ + alert + log

type EventMiddleware struct {
    RetryPolicy RetryPolicy
    DLQTopic    string
    Logger      *zap.Logger
    Tracer      trace.Tracer
}

type RetryPolicy struct {
    MaxRetries      int
    InitialInterval time.Duration
    Multiplier      float64
    MaxInterval     time.Duration
    Jitter          bool
}

var DefaultRetryPolicy = RetryPolicy{
    MaxRetries:      5,
    InitialInterval: time.Second,
    Multiplier:      5.0,
    MaxInterval:     30 * time.Minute,
    Jitter:          true,
}
```

---

## 14. INFRAESTRUCTURA: DOCKER Y CRON JOBS

### 14.1 Docker Compose Completo

```yaml
# docker-compose.yml
version: '3.9'

services:
  # ================================================
  # API Service
  # ================================================
  api:
    build:
      context: .
      dockerfile: docker/api/Dockerfile
      target: production
    container_name: dentalos_api
    ports:
      - "3000:3000"
    environment:
      - APP_ENV=production
      - CONFIG_PATH=/app/config
    volumes:
      - ./config:/app/config:ro
      - ./secrets:/run/secrets:ro
    depends_on:
      postgres:
        condition: service_healthy
      redis:
        condition: service_healthy
    restart: unless-stopped
    healthcheck:
      test: ["CMD", "wget", "-qO-", "http://localhost:3000/health"]
      interval: 30s
      timeout: 10s
      retries: 3
    labels:
      - "traefik.enable=true"
      - "traefik.http.routers.api.rule=Host(`api.dentalos.app`)"
      - "traefik.http.routers.api.tls.certresolver=letsencrypt"
    deploy:
      resources:
        limits:
          cpus: '2.0'
          memory: 512M

  # ================================================
  # Event Worker (Watermill consumers)
  # ================================================
  worker:
    build:
      context: .
      dockerfile: docker/worker/Dockerfile
    container_name: dentalos_worker
    environment:
      - APP_ENV=production
    depends_on:
      - postgres
      - redis
    restart: unless-stopped
    deploy:
      replicas: 2
      resources:
        limits:
          cpus: '1.0'
          memory: 256M

  # ================================================
  # Scheduler (Cron Jobs)
  # ================================================
  scheduler:
    build:
      context: .
      dockerfile: docker/scheduler/Dockerfile
    container_name: dentalos_scheduler
    depends_on:
      - postgres
      - redis
    restart: unless-stopped
    deploy:
      replicas: 1   # Single instance para evitar doble ejecución
      resources:
        limits:
          cpus: '0.5'
          memory: 128M

  # ================================================
  # PostgreSQL
  # ================================================
  postgres:
    image: pgvector/pgvector:pg16
    container_name: dentalos_postgres
    environment:
      POSTGRES_DB: dentalos
      POSTGRES_USER: dentalos_user
      POSTGRES_PASSWORD_FILE: /run/secrets/db_password
    volumes:
      - postgres_data:/var/lib/postgresql/data
      - ./docker/postgres/init.sql:/docker-entrypoint-initdb.d/init.sql
      - ./docker/postgres/postgresql.conf:/etc/postgresql/postgresql.conf
    ports:
      - "5432:5432"   # Solo en desarrollo
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U dentalos_user -d dentalos"]
      interval: 10s
      timeout: 5s
      retries: 5
    restart: unless-stopped
    secrets:
      - db_password

  # PostgreSQL Read Replica
  postgres_replica:
    image: pgvector/pgvector:pg16
    container_name: dentalos_postgres_replica
    environment:
      POSTGRES_DB: dentalos
      POSTGRES_USER: dentalos_user
      POSTGRES_PASSWORD_FILE: /run/secrets/db_password
      POSTGRES_MASTER_HOST: postgres
    depends_on:
      - postgres
    restart: unless-stopped
    secrets:
      - db_password

  # ================================================
  # Redis
  # ================================================
  redis:
    image: redis:7-alpine
    container_name: dentalos_redis
    command: redis-server --requirepass ${REDIS_PASSWORD} --appendonly yes
    volumes:
      - redis_data:/data
    ports:
      - "6379:6379"   # Solo en desarrollo
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 10s
      timeout: 5s
      retries: 5
    restart: unless-stopped
    deploy:
      resources:
        limits:
          memory: 256M

  # ================================================
  # MinIO (Almacenamiento de archivos)
  # ================================================
  minio:
    image: minio/minio:latest
    container_name: dentalos_minio
    command: server /data --console-address ":9001"
    environment:
      MINIO_ROOT_USER: ${MINIO_ACCESS_KEY}
      MINIO_ROOT_PASSWORD: ${MINIO_SECRET_KEY}
    volumes:
      - minio_data:/data
    ports:
      - "9000:9000"
      - "9001:9001"
    healthcheck:
      test: ["CMD", "curl", "-f", "http://localhost:9000/minio/health/live"]
      interval: 30s
    restart: unless-stopped

  # ================================================
  # Traefik (Reverse Proxy)
  # ================================================
  traefik:
    image: traefik:v3
    container_name: dentalos_traefik
    command:
      - "--api.insecure=false"
      - "--providers.docker=true"
      - "--entrypoints.web.address=:80"
      - "--entrypoints.websecure.address=:443"
      - "--certificatesresolvers.letsencrypt.acme.email=ssl@dentalos.app"
      - "--certificatesresolvers.letsencrypt.acme.storage=/acme.json"
      - "--certificatesresolvers.letsencrypt.acme.tlschallenge=true"
    ports:
      - "80:80"
      - "443:443"
    volumes:
      - /var/run/docker.sock:/var/run/docker.sock:ro
      - traefik_data:/acme.json
    restart: unless-stopped

  # ================================================
  # Observabilidad
  # ================================================
  prometheus:
    image: prom/prometheus:latest
    container_name: dentalos_prometheus
    volumes:
      - ./docker/prometheus/prometheus.yml:/etc/prometheus/prometheus.yml
      - prometheus_data:/prometheus
    restart: unless-stopped

  grafana:
    image: grafana/grafana:latest
    container_name: dentalos_grafana
    environment:
      GF_SECURITY_ADMIN_PASSWORD: ${GRAFANA_PASSWORD}
    volumes:
      - grafana_data:/var/lib/grafana
      - ./docker/grafana/dashboards:/etc/grafana/provisioning/dashboards
    depends_on:
      - prometheus
    restart: unless-stopped

volumes:
  postgres_data:
  redis_data:
  minio_data:
  traefik_data:
  prometheus_data:
  grafana_data:

secrets:
  db_password:
    file: ./secrets/db_password.txt
```

### 14.2 Cron Jobs Schedule

```go
// internal/interfaces/cron/jobs/registry.go

func RegisterJobs(scheduler *cron.Cron, deps Dependencies) {
    // ================================================
    // RECORDATORIOS Y CONFIRMACIONES
    // ================================================
    
    // Cada 15 minutos: verificar citas que necesitan recordatorio T-72h
    scheduler.AddFunc("*/15 * * * *", jobs.SendAppointmentReminders72h(deps))
    
    // Cada 15 minutos: enviar recordatorios T-24h y solicitar confirmación
    scheduler.AddFunc("*/15 * * * *", jobs.SendConfirmationRequests(deps))
    
    // Cada 30 minutos: enviar recordatorios T-2h (SMS)
    scheduler.AddFunc("*/30 * * * *", jobs.SendLastMinuteReminders(deps))
    
    // Cada 5 minutos: detectar no-shows (cita + N min sin check-in)
    scheduler.AddFunc("*/5 * * * *", jobs.DetectNoShows(deps))
    
    // Cada hora: enviar encuestas NPS post-cita (T+1h)
    scheduler.AddFunc("0 * * * *", jobs.SendPostVisitSurveys(deps))
    
    // ================================================
    // FACTURACIÓN Y COBROS
    // ================================================
    
    // 9:00 AM diario: CollectorBot ejecuta análisis de cartera vencida
    scheduler.AddFunc("0 9 * * *", jobs.RunCollectionCampaign(deps))
    
    // 8:00 AM diario: Marcar facturas vencidas y emitir evento invoice.overdue
    scheduler.AddFunc("0 8 * * *", jobs.MarkOverdueInvoices(deps))
    
    // Cada día del mes configurado: cobro automático de cuotas de planes de pago
    scheduler.AddFunc("0 10 * * *", jobs.ProcessScheduledPayments(deps))
    
    // 11:00 PM diario: cierre de caja del día
    scheduler.AddFunc("0 23 * * *", jobs.DailyClosing(deps))
    
    // ================================================
    // INVENTARIO
    // ================================================
    
    // 7:00 AM diario: InventoryBot analiza stock y proyecta consumo
    scheduler.AddFunc("0 7 * * *", jobs.InventoryDailyAnalysis(deps))
    
    // Lunes 8:00 AM: reporte semanal de inventario
    scheduler.AddFunc("0 8 * * 1", jobs.WeeklyInventoryReport(deps))
    
    // ================================================
    // MARKETING Y RETENCIÓN
    // ================================================
    
    // 9:00 AM diario: detección de pacientes inactivos
    scheduler.AddFunc("0 9 * * *", jobs.DetectInactivePatients(deps))
    
    // 9:00 AM diario: campañas de cumpleaños
    scheduler.AddFunc("0 9 * * *", jobs.SendBirthdayCampaigns(deps))
    
    // Domingo 10:00 PM: MarketingBot prepara campañas de la semana
    scheduler.AddFunc("0 22 * * 0", jobs.PrepareWeeklyCampaigns(deps))
    
    // ================================================
    // ANALYTICS Y REPORTES
    // ================================================
    
    // Lunes 8:00 AM: AnalyticsBot envía informe semanal a owners
    scheduler.AddFunc("0 8 * * 1", jobs.SendWeeklyAnalyticsReport(deps))
    
    // 11:59 PM último día del mes: cierre mensual y reporte
    scheduler.AddFunc("59 23 28-31 * *", jobs.MonthlyClosingIfLastDay(deps))
    
    // ================================================
    // MANTENIMIENTO
    // ================================================
    
    // 3:00 AM: limpieza de tokens expirados en Redis
    scheduler.AddFunc("0 3 * * *", jobs.CleanExpiredTokens(deps))
    
    // 4:00 AM: limpieza de notificaciones antiguas (>90 días)
    scheduler.AddFunc("0 4 * * *", jobs.CleanOldNotifications(deps))
    
    // Domingos 2:00 AM: vacuum analítico de tablas grandes
    scheduler.AddFunc("0 2 * * 0", jobs.DatabaseMaintenance(deps))
    
    // Cada hora: actualizar métricas de ocupación de agenda
    scheduler.AddFunc("0 * * * *", jobs.UpdateOccupancyMetrics(deps))
    
    // ================================================
    // SEGUROS MÉDICOS
    // ================================================
    
    // 10:00 AM diario: seguimiento de reclamaciones pendientes a aseguradoras
    scheduler.AddFunc("0 10 * * *", jobs.FollowUpInsuranceClaims(deps))
    
    // ================================================
    // SUSCRIPCIONES SAAS
    // ================================================
    
    // 8:00 AM: renovaciones y vencimientos de planes
    scheduler.AddFunc("0 8 * * *", jobs.ProcessSubscriptionRenewals(deps))
}
```

---

## 15. PLAN DE SPRINTS

### Sprint 0 — Fundamentos de Infraestructura (2 semanas)
**Objetivo:** Tener el esqueleto del proyecto funcional con CI/CD

| Tarea | Descripción |
|---|---|
| S0-01 | Setup de repositorio, estructura Clean Architecture Go |
| S0-02 | Docker Compose completo (postgres, redis, api, worker, scheduler) |
| S0-03 | Configuración Viper multi-env (dev, staging, prod) |
| S0-04 | Logger Zap estructurado con correlation_id |
| S0-05 | Fiber v3: setup, middleware base (logger, recover, cors, requestid) |
| S0-06 | Migrations con golang-migrate, scripts base |
| S0-07 | JWE auth middleware completo con refresh token rotation |
| S0-08 | Redis client con connection pooling |
| S0-09 | Watermill setup con Redis Streams |
| S0-10 | CI/CD GitHub Actions (test, lint, build, deploy) |
| S0-11 | Prometheus + Grafana básico |
| S0-12 | RLS policies base en PostgreSQL |
| S0-13 | Rate limiting middleware con Redis |
| S0-14 | Estándar de respuesta: SuccessResponse / ErrorResponse |
| S0-15 | Testing infrastructure: testify, gomock, test containers |

**Entregable:** Proyecto compilable, con autenticación funcional, CI verde

---

### Sprint 1 — Gestión de Clínica y Usuarios (2 semanas)
**Módulo:** CLINIC, USERS, AUTH  
**Bounded Context:** Clinic

| Tarea | Descripción |
|---|---|
| S1-01 | Modelo de dominio: Clinic, Branch, User, Role, Permission |
| S1-02 | Migrations: clinics, branches, users, roles, permissions, user_roles |
| S1-03 | RLS policies para tablas del módulo |
| S1-04 | Use cases: CreateClinic, UpdateClinic, GetClinic |
| S1-05 | Use cases: CreateBranch, UpdateBranch, ListBranches |
| S1-06 | Use cases: CreateUser, UpdateUser, DeactivateUser, ListUsers |
| S1-07 | Use cases: AssignRole, RevokeRole, UpdatePermissions |
| S1-08 | Handlers HTTP: CRUD clínica, sedes, usuarios |
| S1-09 | Handler: onboarding wizard (multi-step) |
| S1-10 | Handler: gestión de horarios de atención |
| S1-11 | Handler: configuración de sillas/boxes |
| S1-12 | Auth handlers: login, logout, refresh, forgot-password |
| S1-13 | 2FA: TOTP generation, verification, backup codes |
| S1-14 | Gestión de tarifario de servicios (catálogo de tratamientos) |
| S1-15 | Tests unitarios y de integración (>80% coverage domain) |

**Entregable:** Clínica configurable, usuarios y roles funcionales

---

### Sprint 2 — Gestión de Pacientes (2 semanas)
**Módulo:** PATIENT  
**Bounded Context:** Patient

| Tarea | Descripción |
|---|---|
| S2-01 | Modelo de dominio: Patient, PersonalInfo, ContactInfo, MedicalHistory |
| S2-02 | Migrations: patients, patient_insurance, patient_contacts, patient_tags |
| S2-03 | RLS policies: paciente solo ve los suyos según rol |
| S2-04 | Use cases: CreatePatient, UpdatePatient, ArchivePatient |
| S2-05 | Use case: SearchPatients (fuzzy search, filtros avanzados) |
| S2-06 | Use case: DuplicateDetection |
| S2-07 | Use case: ManageMinors (tutores legales) |
| S2-08 | Use case: ManageInsurance |
| S2-09 | Handlers HTTP: CRUD pacientes |
| S2-10 | Handler: búsqueda avanzada con paginación |
| S2-11 | Handler: portal del paciente (registro propio) |
| S2-12 | Import de pacientes desde Excel (plantilla) |
| S2-13 | Consentimientos informados: plantillas y firma digital básica |
| S2-14 | Evento domain: patient.created → welcome sequence |
| S2-15 | Tests unitarios y de integración |

**Entregable:** Gestión completa de pacientes operativa

---

### Sprint 3 — Agendamiento Inteligente (3 semanas)
**Módulo:** APPOINTMENT  
**Bounded Context:** Appointment

| Tarea | Descripción |
|---|---|
| S3-01 | Modelo de dominio: Appointment, Chair, Schedule, Slot, WaitList |
| S3-02 | Migrations: appointments, chairs, schedules, waitlist, reminder_logs |
| S3-03 | Use case: GetAvailableSlots (validaciones múltiples) |
| S3-04 | Use case: BookAppointment (con validaciones de conflicto) |
| S3-05 | Use case: CancelAppointment (política, penalización) |
| S3-06 | Use case: RescheduleAppointment |
| S3-07 | Use case: RecurringAppointments |
| S3-08 | Use case: EmergencyAppointment |
| S3-09 | Use case: CheckIn (digital y presencial) |
| S3-10 | Handlers HTTP: CRUD citas, agenda, disponibilidad |
| S3-11 | WebSocket: agenda en tiempo real (actualizaciones en vivo) |
| S3-12 | Cron: ReminderWorker completo (72h, 24h, 2h, post-visita) |
| S3-13 | Cron: DetectNoShows con penalización automática |
| S3-14 | Lista de espera: lógica de activación al cancelar |
| S3-15 | Integración Watermill: appointment.* events → handlers |
| S3-16 | SchedulerBot AI Agent (versión básica, sin voz) |
| S3-17 | Tests: escenarios de conflicto, concurrencia |

**Entregable:** Agenda completa con recordatorios y AI Agent básico

---

### Sprint 4 — Historia Clínica Electrónica (3 semanas)
**Módulo:** CLINICAL  
**Bounded Context:** Clinical

| Tarea | Descripción |
|---|---|
| S4-01 | Modelo de dominio: ClinicalRecord, Odontogram, Diagnosis, TreatmentPlan |
| S4-02 | Value Objects: Tooth, ToothStatus, Prescription, Vitals |
| S4-03 | Migrations: clinical_records, odontogram_teeth, diagnoses, treatment_plans |
| S4-04 | Migrations: prescriptions, clinical_attachments, clinical_ai_insights |
| S4-05 | Use case: CreateClinicalRecord |
| S4-06 | Use case: UpdateOdontogram (con versioning) |
| S4-07 | Use case: CreateTreatmentPlan + phases |
| S4-08 | Use case: AdvanceTreatmentPhase |
| S4-09 | Use case: AddPrescription (con validación de alergias) |
| S4-10 | Use case: AttachImage (radiografía, foto intraoral) |
| S4-11 | Use case: SignClinicalRecord (firma digital odontólogo) |
| S4-12 | Handler: API de historia clínica (append-only, immutable) |
| S4-13 | Handler: generación PDF de odontograma y historia |
| S4-14 | Handler: consentimientos informados con firma digital |
| S4-15 | Almacenamiento MinIO: imágenes clínicas cifradas |
| S4-16 | DiagnosticAssist AI Agent: resumen de historial |
| S4-17 | DiagnosticAssist: análisis básico de radiografías (OpenAI Vision) |
| S4-18 | DiagnosticAssist: dictado de voz + transcripción |
| S4-19 | pgvector: embeddings de historias clínicas para búsqueda |
| S4-20 | Tests completos del dominio clínico |

**Entregable:** Historia clínica electrónica completa con asistencia AI

---

### Sprint 5 — Facturación y Cobros (3 semanas)
**Módulo:** BILLING  
**Bounded Context:** Billing

| Tarea | Descripción |
|---|---|
| S5-01 | Modelo de dominio: Invoice, Payment, PaymentPlan, InsuranceClaim |
| S5-02 | Value Objects: Money, Discount, Tax, PaymentMethod |
| S5-03 | Migrations: invoices, invoice_items, payments, payment_plans |
| S5-04 | Migrations: insurance_claims, collection_activities |
| S5-05 | Use case: GenerateInvoice (automática post-cita) |
| S5-06 | Use case: ApplyPayment (múltiples métodos, parcial) |
| S5-07 | Use case: CreatePaymentPlan |
| S5-08 | Use case: ProcessScheduledPayment (cobro automático de cuotas) |
| S5-09 | Use case: CreateInsuranceClaim |
| S5-10 | Use case: ApplyInsurancePayment |
| S5-11 | Integración PSP: Stripe / Wompi (tokenización de tarjeta) |
| S5-12 | Handler: API de facturación completa |
| S5-13 | Handler: generación PDF de facturas |
| S5-14 | Cron: MarkOverdueInvoices |
| S5-15 | Cron: ProcessScheduledPayments |
| S5-16 | CollectorBot AI Agent completo |
| S5-17 | Integración facturación electrónica (DIAN Colombia) |
| S5-18 | Reporte: cierre de caja diario |
| S5-19 | Tests: escenarios de pago, planes de cuotas |

**Entregable:** Facturación completa con cobros automáticos y CollectorBot

---

### Sprint 6 — Inventario y Proveedores (2 semanas)
**Módulo:** INVENTORY  
**Bounded Context:** Inventory

| Tarea | Descripción |
|---|---|
| S6-01 | Modelo de dominio: Product, StockLocation, Supplier, PurchaseOrder |
| S6-02 | Migrations: products, stock_movements, purchase_orders, suppliers |
| S6-03 | Use case: UpdateStock (entrada, salida, ajuste, traslado) |
| S6-04 | Use case: CreatePurchaseOrder (con aprobación por monto) |
| S6-05 | Use case: ReceivePurchaseOrder |
| S6-06 | Use case: AutoConsumeByAppointment |
| S6-07 | Handler: API inventario completa |
| S6-08 | Handler: API proveedores y órdenes de compra |
| S6-09 | Cron: InventoryDailyAnalysis |
| S6-10 | InventoryBot AI Agent completo |
| S6-11 | Alertas: stock crítico, bajo, vencimiento |
| S6-12 | Tests del dominio de inventario |

**Entregable:** Gestión de inventario automatizada con InventoryBot

---

### Sprint 7 — Marketing y CRM (2 semanas)
**Módulo:** MARKETING  
**Bounded Context:** Marketing

| Tarea | Descripción |
|---|---|
| S7-01 | Modelo de dominio: Campaign, Segment, Message, ReferralProgram |
| S7-02 | Migrations: campaigns, segments, campaign_sends, referral_codes |
| S7-03 | Integración: WhatsApp Business API (360dialog o Meta directo) |
| S7-04 | Integración: SendGrid email |
| S7-05 | Integración: SMS (Twilio) |
| S7-06 | Use case: CreateCampaign, ExecuteCampaign |
| S7-07 | Use case: SegmentPatients (segmentación dinámica) |
| S7-08 | Use case: TrackCampaignMetrics |
| S7-09 | Use case: ManageReferrals |
| S7-10 | MarketingBot AI Agent completo |
| S7-11 | Cron: campañas de cumpleaños, inactivos, seguimiento |
| S7-12 | Bandeja de entrada unificada (inbox multicanal) |
| S7-13 | NPS: solicitud automática y dashboard |
| S7-14 | Tests del módulo de marketing |

**Entregable:** CRM automatizado con MarketingBot y campañas multicanal

---

### Sprint 8 — Analytics y Reportes (2 semanas)
**Módulo:** ANALYTICS  
**Bounded Context:** Analytics

| Tarea | Descripción |
|---|---|
| S8-01 | Modelo de vistas materializadas para métricas (PostgreSQL) |
| S8-02 | Migrations: metric_snapshots, daily_summaries, kpi_targets |
| S8-03 | Use case: GetDashboardMetrics |
| S8-04 | Use case: GetAppointmentReport |
| S8-05 | Use case: GetFinancialReport |
| S8-06 | Use case: GetDentistPerformance |
| S8-07 | Use case: ForecastRevenue (AI) |
| S8-08 | Handler: API de reportes con filtros flexibles |
| S8-09 | Handler: exportación PDF/Excel |
| S8-10 | AnalyticsBot: text-to-SQL seguro |
| S8-11 | AnalyticsBot: informe semanal automático |
| S8-12 | Integración Google Data Studio / Power BI (API) |
| S8-13 | Cron: actualización de vistas materializadas |
| S8-14 | Tests de reportes y precisión de métricas |

**Entregable:** Dashboard completo con AnalyticsBot y reportes automáticos

---

### Sprint 9 — Portal del Paciente + App Mobile (3 semanas)
**Módulo:** PATIENT_PORTAL

| Tarea | Descripción |
|---|---|
| S9-01 | Auth del paciente (email/phone + OTP) |
| S9-02 | Portal web: ver historial de citas |
| S9-03 | Portal web: autoagendamiento |
| S9-04 | Portal web: pago de facturas pendientes |
| S9-05 | Portal web: actualizar datos de contacto |
| S9-06 | Portal web: ver historial clínico básico |
| S9-07 | Check-in digital con QR |
| S9-08 | Push notifications (FCM) |
| S9-09 | Firma digital de consentimientos en tablet |
| S9-10 | Integración pago en portal (PSP) |

---

### Sprint 10 — Superadmin + Suscripciones SaaS (2 semanas)
**Módulo:** SAAS_ADMIN

| Tarea | Descripción |
|---|---|
| S10-01 | Panel superadmin: gestión de tenants |
| S10-02 | Gestión de planes (FREE/STARTER/PRO/ENTERPRISE) |
| S10-03 | Integración Stripe Billing (suscripciones, webhooks) |
| S10-04 | Métricas de uso por tenant (seats, storage, API calls) |
| S10-05 | Feature flags por plan y por tenant |
| S10-06 | Onboarding email sequences (Resend/SendGrid) |
| S10-07 | Soporte técnico: tickets básicos |
| S10-08 | Audit logs globales |
| S10-09 | Documentación API (Swagger/OpenAPI auto-generada) |
| S10-10 | Tests de regresión end-to-end |

**Entregable:** Plataforma SaaS lista para venta con panel de control

---

## 16. ESQUEMAS DE BASE DE DATOS

### 16.1 Tablas Principales

```sql
-- ================================================
-- CLINICS (TENANT ROOT)
-- ================================================
CREATE TABLE clinics (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name            VARCHAR(255) NOT NULL,
    legal_name      VARCHAR(255),
    tax_id          VARCHAR(50),
    country_code    CHAR(2) NOT NULL DEFAULT 'CO',
    timezone        VARCHAR(50) NOT NULL DEFAULT 'America/Bogota',
    plan            VARCHAR(20) NOT NULL DEFAULT 'FREE',
    plan_expires_at TIMESTAMPTZ,
    status          VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
    settings        JSONB NOT NULL DEFAULT '{}',
    logo_url        TEXT,
    primary_color   CHAR(7),
    stripe_customer_id VARCHAR(100),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at      TIMESTAMPTZ
);

-- ================================================
-- BRANCHES (SEDES)
-- ================================================
CREATE TABLE branches (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID NOT NULL REFERENCES clinics(id),
    name            VARCHAR(255) NOT NULL,
    address         TEXT NOT NULL,
    city            VARCHAR(100) NOT NULL,
    phone           VARCHAR(20),
    email           VARCHAR(255),
    is_main         BOOLEAN NOT NULL DEFAULT FALSE,
    settings        JSONB NOT NULL DEFAULT '{}',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at      TIMESTAMPTZ
);
CREATE INDEX idx_branches_clinic_id ON branches(clinic_id);

-- ================================================
-- USERS
-- ================================================
CREATE TABLE users (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID NOT NULL REFERENCES clinics(id),
    branch_id       UUID REFERENCES branches(id),
    email           VARCHAR(255) NOT NULL,
    phone           VARCHAR(20),
    password_hash   TEXT NOT NULL,
    first_name      VARCHAR(100) NOT NULL,
    last_name       VARCHAR(100) NOT NULL,
    role            VARCHAR(50) NOT NULL,
    license_number  VARCHAR(100),   -- Para odontólogos
    specialties     TEXT[],         -- Para odontólogos
    commission_rate DECIMAL(5,2),   -- Para odontólogos
    totp_secret     TEXT,
    totp_enabled    BOOLEAN DEFAULT FALSE,
    status          VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
    last_login_at   TIMESTAMPTZ,
    avatar_url      TEXT,
    preferences     JSONB NOT NULL DEFAULT '{}',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at      TIMESTAMPTZ,
    UNIQUE(email, clinic_id)
);
CREATE INDEX idx_users_clinic_id ON users(clinic_id);
CREATE INDEX idx_users_email ON users(email);

-- ================================================
-- PATIENTS
-- ================================================
CREATE TABLE patients (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id           UUID NOT NULL REFERENCES clinics(id),
    external_id         VARCHAR(100),   -- ID en sistema externo si migra
    document_type       VARCHAR(20),
    document_number     VARCHAR(50),
    first_name          VARCHAR(100) NOT NULL,
    last_name           VARCHAR(100) NOT NULL,
    date_of_birth       DATE,
    gender              VARCHAR(10),
    email               VARCHAR(255),
    phone               VARCHAR(20) NOT NULL,
    phone_secondary     VARCHAR(20),
    address             TEXT,
    city                VARCHAR(100),
    emergency_contact   JSONB,
    medical_history     JSONB NOT NULL DEFAULT '{}',   -- alergias, enfermedades, medicamentos
    insurance_info      JSONB,
    acquisition_source  VARCHAR(100),
    referred_by         UUID REFERENCES patients(id),
    lifetime_value      DECIMAL(12,2) NOT NULL DEFAULT 0,
    churn_risk_score    DECIMAL(3,2) NOT NULL DEFAULT 0,    -- 0-1
    pltv_score          DECIMAL(12,2) NOT NULL DEFAULT 0,
    no_show_count       INT NOT NULL DEFAULT 0,
    last_visit_at       TIMESTAMPTZ,
    next_visit_at       TIMESTAMPTZ,
    status              VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
    tags                TEXT[],
    notes               TEXT,
    consent_data_at     TIMESTAMPTZ,
    consent_marketing   BOOLEAN NOT NULL DEFAULT FALSE,
    portal_enabled      BOOLEAN NOT NULL DEFAULT FALSE,
    portal_password_hash TEXT,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at          TIMESTAMPTZ
);
CREATE INDEX idx_patients_clinic_id ON patients(clinic_id);
CREATE INDEX idx_patients_phone ON patients(clinic_id, phone);
CREATE INDEX idx_patients_document ON patients(clinic_id, document_number);
CREATE INDEX idx_patients_name ON patients USING gin(to_tsvector('spanish', first_name || ' ' || last_name));
CREATE INDEX idx_patients_status ON patients(clinic_id, status);

-- ================================================
-- APPOINTMENTS
-- ================================================
CREATE TABLE appointments (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id           UUID NOT NULL REFERENCES clinics(id),
    branch_id           UUID NOT NULL REFERENCES branches(id),
    patient_id          UUID NOT NULL REFERENCES patients(id),
    dentist_id          UUID NOT NULL REFERENCES users(id),
    chair_id            UUID REFERENCES chairs(id),
    treatment_ids       UUID[],
    status              VARCHAR(30) NOT NULL DEFAULT 'SCHEDULED',
    scheduled_at        TIMESTAMPTZ NOT NULL,
    duration_minutes    INT NOT NULL DEFAULT 30,
    ends_at             TIMESTAMPTZ NOT NULL,
    notes               TEXT,
    internal_notes      TEXT,
    source              VARCHAR(30) NOT NULL DEFAULT 'RECEPTIONIST',  -- ONLINE|AI_AGENT|WALK_IN|PHONE
    check_in_at         TIMESTAMPTZ,
    started_at          TIMESTAMPTZ,
    completed_at        TIMESTAMPTZ,
    cancellation_reason TEXT,
    cancelled_by        UUID REFERENCES users(id),
    no_show_penalty     DECIMAL(10,2),
    reminder_72h_at     TIMESTAMPTZ,
    reminder_24h_at     TIMESTAMPTZ,
    reminder_2h_at      TIMESTAMPTZ,
    nps_sent_at         TIMESTAMPTZ,
    nps_score           INT,
    is_emergency        BOOLEAN NOT NULL DEFAULT FALSE,
    metadata            JSONB NOT NULL DEFAULT '{}',
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_appointments_clinic_id ON appointments(clinic_id);
CREATE INDEX idx_appointments_patient_id ON appointments(patient_id);
CREATE INDEX idx_appointments_dentist_id ON appointments(dentist_id, scheduled_at);
CREATE INDEX idx_appointments_scheduled_at ON appointments(clinic_id, scheduled_at);
CREATE INDEX idx_appointments_status ON appointments(clinic_id, status);

-- ================================================
-- INVOICES
-- ================================================
CREATE TABLE invoices (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID NOT NULL REFERENCES clinics(id),
    patient_id      UUID NOT NULL REFERENCES patients(id),
    appointment_id  UUID REFERENCES appointments(id),
    number          VARCHAR(50) NOT NULL,
    status          VARCHAR(20) NOT NULL DEFAULT 'DRAFT',
    subtotal        DECIMAL(12,2) NOT NULL DEFAULT 0,
    discount_total  DECIMAL(12,2) NOT NULL DEFAULT 0,
    tax_total       DECIMAL(12,2) NOT NULL DEFAULT 0,
    total           DECIMAL(12,2) NOT NULL DEFAULT 0,
    paid_amount     DECIMAL(12,2) NOT NULL DEFAULT 0,
    balance_due     DECIMAL(12,2) GENERATED ALWAYS AS (total - paid_amount) STORED,
    currency        CHAR(3) NOT NULL DEFAULT 'COP',
    issued_at       TIMESTAMPTZ,
    due_date        DATE NOT NULL,
    notes           TEXT,
    internal_notes  TEXT,
    electronic_invoice_id VARCHAR(100),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(clinic_id, number)
);
CREATE INDEX idx_invoices_clinic_id ON invoices(clinic_id);
CREATE INDEX idx_invoices_patient_id ON invoices(patient_id);
CREATE INDEX idx_invoices_status ON invoices(clinic_id, status);
CREATE INDEX idx_invoices_due_date ON invoices(clinic_id, due_date) WHERE status NOT IN ('PAID', 'CANCELLED');

-- ================================================
-- CLINICAL RECORDS
-- ================================================
CREATE TABLE clinical_records (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID NOT NULL REFERENCES clinics(id),
    patient_id      UUID NOT NULL REFERENCES patients(id),
    appointment_id  UUID REFERENCES appointments(id),
    dentist_id      UUID NOT NULL REFERENCES users(id),
    chief_complaint TEXT,
    clinical_notes  TEXT,
    diagnosis_codes TEXT[],
    vitals          JSONB,
    odontogram      JSONB NOT NULL DEFAULT '{}',   -- estado por diente
    is_signed       BOOLEAN NOT NULL DEFAULT FALSE,
    signed_at       TIMESTAMPTZ,
    signed_hash     TEXT,
    ai_insights     JSONB,                          -- sugerencias AI
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
-- Tabla append-only: sin updates de contenido clínico
-- Solo se pueden añadir evoluciones/notas

CREATE TABLE clinical_record_evolutions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    clinical_record_id UUID NOT NULL REFERENCES clinical_records(id),
    dentist_id      UUID NOT NULL REFERENCES users(id),
    notes           TEXT NOT NULL,
    odontogram_delta JSONB,   -- cambios al odontograma
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- ================================================
-- OUTBOX TABLE (Transactional Outbox Pattern)
-- ================================================
CREATE TABLE outbox_events (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID,
    aggregate_type  VARCHAR(100) NOT NULL,
    aggregate_id    UUID NOT NULL,
    event_type      VARCHAR(200) NOT NULL,
    payload         JSONB NOT NULL,
    headers         JSONB NOT NULL DEFAULT '{}',
    status          VARCHAR(20) NOT NULL DEFAULT 'PENDING',
    attempts        INT NOT NULL DEFAULT 0,
    next_retry_at   TIMESTAMPTZ,
    processed_at    TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_outbox_pending ON outbox_events(status, next_retry_at) WHERE status = 'PENDING';
```

---

## 17. ESTRUCTURA DE PROYECTO GO

```
dentalos/
├── cmd/
│   ├── api/
│   │   └── main.go                 # Composition root HTTP API
│   ├── worker/
│   │   └── main.go                 # Event consumers (Watermill)
│   └── scheduler/
│       └── main.go                 # Cron jobs process
│
├── internal/
│   ├── domain/
│   │   ├── appointment/
│   │   │   ├── appointment.go      # Aggregate root
│   │   │   ├── chair.go
│   │   │   ├── schedule.go
│   │   │   ├── waitlist.go
│   │   │   ├── events.go           # Domain Events
│   │   │   ├── errors.go           # Domain Errors
│   │   │   ├── repository.go       # Repository interface
│   │   │   └── appointment_test.go
│   │   ├── patient/
│   │   │   ├── patient.go
│   │   │   ├── personal_info.go    # Value Object
│   │   │   ├── medical_history.go  # Value Object
│   │   │   ├── events.go
│   │   │   ├── errors.go
│   │   │   └── repository.go
│   │   ├── clinical/
│   │   │   ├── clinical_record.go
│   │   │   ├── odontogram.go       # Value Object complejo
│   │   │   ├── treatment_plan.go
│   │   │   ├── prescription.go
│   │   │   ├── events.go
│   │   │   └── repository.go
│   │   ├── billing/
│   │   │   ├── invoice.go
│   │   │   ├── payment.go
│   │   │   ├── payment_plan.go
│   │   │   ├── money.go            # Value Object
│   │   │   ├── events.go
│   │   │   └── repository.go
│   │   ├── inventory/
│   │   │   ├── product.go
│   │   │   ├── stock_movement.go
│   │   │   ├── purchase_order.go
│   │   │   ├── events.go
│   │   │   └── repository.go
│   │   ├── clinic/
│   │   │   ├── clinic.go
│   │   │   ├── branch.go
│   │   │   ├── user.go
│   │   │   ├── role.go
│   │   │   └── repository.go
│   │   └── shared/
│   │       ├── id.go               # UUID type wrappers
│   │       ├── money.go
│   │       ├── pagination.go
│   │       └── domain_event.go
│   │
│   ├── application/
│   │   ├── appointment/
│   │   │   └── usecases/
│   │   │       ├── book_appointment.go
│   │   │       ├── cancel_appointment.go
│   │   │       ├── get_available_slots.go
│   │   │       └── ...
│   │   ├── patient/usecases/
│   │   ├── clinical/usecases/
│   │   ├── billing/usecases/
│   │   ├── inventory/usecases/
│   │   └── shared/
│   │       ├── command.go          # Command/Query base types
│   │       └── event_publisher.go  # Interface
│   │
│   ├── infrastructure/
│   │   ├── postgres/
│   │   │   ├── connection.go
│   │   │   ├── rls_middleware.go   # Configura SET LOCAL
│   │   │   ├── appointment/
│   │   │   │   ├── repository.go
│   │   │   │   └── queries.sql     # sqlc
│   │   │   └── ...
│   │   ├── redis/
│   │   │   ├── client.go
│   │   │   ├── session_store.go
│   │   │   ├── rate_limiter.go
│   │   │   └── cache.go
│   │   ├── watermill/
│   │   │   ├── publisher.go
│   │   │   ├── subscriber.go
│   │   │   ├── router.go
│   │   │   └── outbox.go           # Transactional outbox relay
│   │   ├── ai/
│   │   │   ├── client.go           # OpenAI/Anthropic wrapper
│   │   │   ├── agents/
│   │   │   │   ├── scheduler_bot.go
│   │   │   │   ├── collector_bot.go
│   │   │   │   ├── inventory_bot.go
│   │   │   │   ├── diagnostic_assist.go
│   │   │   │   ├── marketing_bot.go
│   │   │   │   └── analytics_bot.go
│   │   │   ├── tools/              # Tool implementations (function calling)
│   │   │   └── vector_store.go     # pgvector client
│   │   ├── notifications/
│   │   │   ├── dispatcher.go
│   │   │   ├── whatsapp/
│   │   │   ├── sms/
│   │   │   ├── email/
│   │   │   └── push/
│   │   ├── storage/
│   │   │   ├── minio_client.go
│   │   │   └── file_service.go
│   │   └── payment/
│   │       ├── stripe_client.go
│   │       └── wompi_client.go
│   │
│   └── interfaces/
│       ├── http/
│       │   ├── server.go
│       │   ├── router.go
│       │   ├── middleware/
│       │   │   ├── auth.go
│       │   │   ├── rbac.go
│       │   │   ├── rate_limit.go
│       │   │   ├── tenant.go       # Extrae clinic_id del JWT
│       │   │   ├── request_id.go
│       │   │   └── recovery.go
│       │   ├── handlers/
│       │   │   ├── appointment/
│       │   │   ├── patient/
│       │   │   ├── clinical/
│       │   │   ├── billing/
│       │   │   ├── inventory/
│       │   │   └── auth/
│       │   ├── dto/                # Request/Response DTOs con validate tags
│       │   └── response/
│       │       ├── success.go      # NewSuccess(), NewCreated()
│       │       └── error.go        # NewError(), NewValidationError()
│       ├── events/
│       │   └── handlers/           # Watermill event handlers
│       └── cron/
│           └── jobs/               # Implementación de cron jobs
│
├── migrations/
│   ├── 000001_create_clinics.up.sql
│   ├── 000001_create_clinics.down.sql
│   └── ...
│
├── config/
│   ├── config.go                   # Viper config struct
│   ├── config.dev.yaml
│   ├── config.staging.yaml
│   └── config.prod.yaml
│
├── docker/
│   ├── api/Dockerfile
│   ├── worker/Dockerfile
│   ├── scheduler/Dockerfile
│   └── postgres/init.sql
│
├── scripts/
│   ├── generate.sh                 # sqlc generate
│   ├── migrate.sh
│   └── seed.sh                     # datos de prueba
│
├── tests/
│   ├── integration/
│   └── e2e/
│
├── docker-compose.yml
├── docker-compose.dev.yml
├── Makefile
├── go.mod
└── README.md
```

---

## 18. ANEXOS Y CONVENCIONES

### 18.1 Convenciones de Código Go

```go
// =============================================
// PRINCIPIOS SOLID APLICADOS
// =============================================

// S — Single Responsibility: Un use case = una responsabilidad
type BookAppointmentUseCase struct {
    appointmentRepo appointment.Repository    // Interface, no implementación
    patientRepo     patient.Repository
    publisher       EventPublisher
    validator       *validator.Validate
}

// O — Open/Closed: AI Agents extensibles via interface
type AIAgent interface {
    Name() string
    CanHandle(intent string) bool
    Handle(ctx context.Context, req AgentRequest) (AgentResponse, error)
}

// L — Liskov Substitution: todos los repos implementan la misma interface
type AppointmentRepository interface {
    Create(ctx context.Context, a *Appointment) error
    FindByID(ctx context.Context, id AppointmentID) (*Appointment, error)
    Update(ctx context.Context, a *Appointment) error
    Delete(ctx context.Context, id AppointmentID) error
    FindAvailableSlots(ctx context.Context, q SlotQuery) ([]Slot, error)
}

// I — Interface Segregation: interfaces pequeñas y específicas
type AppointmentReader interface {
    FindByID(ctx context.Context, id AppointmentID) (*Appointment, error)
}
type AppointmentWriter interface {
    Create(ctx context.Context, a *Appointment) error
    Update(ctx context.Context, a *Appointment) error
}

// D — Dependency Inversion: todo depende de abstracciones
func NewBookAppointmentUseCase(
    repo appointment.Repository,   // interface
    notifier Notifier,             // interface
    pub EventPublisher,            // interface
) *BookAppointmentUseCase {
    return &BookAppointmentUseCase{repo: repo, notifier: notifier, pub: pub}
}
```

### 18.2 Convenciones de Naming

```
Tablas DB:          snake_case, plural         (appointments, clinical_records)
Columnas DB:        snake_case                 (scheduled_at, clinic_id)
Go structs:         PascalCase                 (AppointmentID, ClinicalRecord)
Go interfaces:      PascalCase + noun          (AppointmentRepository)
Go use cases:       PascalCase + "UseCase"     (BookAppointmentUseCase)
Go handlers:        PascalCase + "Handler"     (AppointmentHandler)
Go DTOs:            PascalCase + Request/Response (BookAppointmentRequest)
API endpoints:      kebab-case, plural         (/appointments, /clinical-records)
Watermill topics:   dot.notation               (dental.appointment.appointment.scheduled)
Redis keys:         colon:notation             (clinic:{id}:session:{id})
Config keys:        dot.notation               (database.max_connections)
Error codes:        UPPER_CASE with prefix     (AUTH_001, BUS_007)
```

### 18.3 Variables de Entorno (Viper)

```yaml
# config.prod.yaml
app:
  name: "DentalOS"
  env: "production"
  port: 3000
  base_url: "https://api.dentalos.app"

database:
  primary_url: "${DATABASE_URL}"
  replica_url: "${DATABASE_REPLICA_URL}"
  max_open_conns: 25
  max_idle_conns: 5
  conn_max_lifetime: "5m"

redis:
  url: "${REDIS_URL}"
  pool_size: 20

auth:
  private_key_path: "/run/secrets/jwe_private_key.pem"
  public_key_path: "/run/secrets/jwe_public_key.pem"
  access_token_ttl: "15m"
  refresh_token_ttl: "720h"
  cookie_domain: ".dentalos.app"
  cookie_secure: true

ai:
  provider: "openai"
  api_key: "${OPENAI_API_KEY}"
  model: "gpt-4o"
  vision_model: "gpt-4o"
  embedding_model: "text-embedding-3-large"
  max_tokens: 4096
  timeout: "30s"

notifications:
  whatsapp:
    api_url: "${WHATSAPP_API_URL}"
    api_key: "${WHATSAPP_API_KEY}"
    business_phone: "${WHATSAPP_PHONE}"
  sendgrid:
    api_key: "${SENDGRID_API_KEY}"
    from_email: "noreply@dentalos.app"
  twilio:
    account_sid: "${TWILIO_ACCOUNT_SID}"
    auth_token: "${TWILIO_AUTH_TOKEN}"
    phone_number: "${TWILIO_PHONE}"

storage:
  endpoint: "${MINIO_ENDPOINT}"
  access_key: "${MINIO_ACCESS_KEY}"
  secret_key: "${MINIO_SECRET_KEY}"
  bucket_clinical: "dentalos-clinical"
  bucket_documents: "dentalos-documents"

payment:
  stripe_secret_key: "${STRIPE_SECRET_KEY}"
  stripe_webhook_secret: "${STRIPE_WEBHOOK_SECRET}"
  wompi_private_key: "${WOMPI_PRIVATE_KEY}"
```

### 18.4 Makefile

```makefile
# Makefile
.PHONY: dev build test migrate lint

dev:
	docker compose -f docker-compose.dev.yml up --build

build:
	docker compose build

test:
	go test ./... -race -coverprofile=coverage.out
	go tool cover -html=coverage.out

test-unit:
	go test ./internal/domain/... ./internal/application/... -race

test-integration:
	go test ./tests/integration/... -race -tags integration

migrate-up:
	migrate -path migrations -database "${DATABASE_URL}" up

migrate-down:
	migrate -path migrations -database "${DATABASE_URL}" down 1

generate:
	sqlc generate
	wire ./...

lint:
	golangci-lint run ./...

swagger:
	swag init -g cmd/api/main.go -o docs/swagger

seed:
	go run scripts/seed.go

logs:
	docker compose logs -f api worker scheduler
```

---

*Documento generado para DentalOS v1.0.0 — Especificación completa lista para implementación con AI Agents.*

*Cada sprint debe comenzar con revisión de este documento, actualización de contexto y alineación del equipo. El backlog de cada sprint se gestiona en el sistema de tickets del equipo con referencia a los IDs de esta especificación (ej: RF-AGD-004, S3-16).*
