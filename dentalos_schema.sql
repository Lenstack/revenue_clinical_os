-- ============================================================
--  DentalOS SaaS — Schema PostgreSQL 16+  (Production-Ready)
--  Versión: 1.0.0
--  Módulos: Clinic · Patient · Appointment · Clinical · Billing
--           Inventory · Marketing · Analytics · Communications · SaaS Admin
--  Características: Multi-tenant RLS · Soft-delete · Audit Log ·
--                   Transactional Outbox · pgvector · Materialized Views
-- ============================================================

-- ============================================================
-- 0. EXTENSIONS
-- ============================================================
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";
CREATE EXTENSION IF NOT EXISTS "pg_trgm";
CREATE EXTENSION IF NOT EXISTS "unaccent";
CREATE EXTENSION IF NOT EXISTS "vector";         -- pgvector para embeddings AI

-- ============================================================
-- 1. ENUMS
-- ============================================================

-- Clínica / tenant
CREATE TYPE clinic_plan    AS ENUM ('FREE','STARTER','PRO','ENTERPRISE');
CREATE TYPE clinic_status  AS ENUM ('ACTIVE','SUSPENDED','CANCELLED','PENDING_SETUP');

-- Usuarios
CREATE TYPE user_role      AS ENUM ('SUPERADMIN','OWNER','ADMIN','DENTIST','ASSISTANT','RECEPTIONIST','PATIENT');
CREATE TYPE user_status    AS ENUM ('ACTIVE','INACTIVE','SUSPENDED','PENDING_VERIFICATION');

-- Pacientes
CREATE TYPE patient_status AS ENUM ('ACTIVE','INACTIVE','PROSPECT','BLACKLISTED','ARCHIVED');
CREATE TYPE gender_type    AS ENUM ('MALE','FEMALE','OTHER','PREFER_NOT_TO_SAY');
CREATE TYPE document_type  AS ENUM ('CC','CE','TI','PP','NIT','RUT','DNI','OTHER');

-- Citas
CREATE TYPE appointment_status AS ENUM (
    'SCHEDULED','CONFIRMED','CHECKED_IN','IN_PROGRESS',
    'COMPLETED','CANCELLED','NO_SHOW','RESCHEDULED'
);
CREATE TYPE booking_source AS ENUM (
    'RECEPTIONIST','ONLINE','AI_AGENT','PHONE','WHATSAPP','WALK_IN','REFERRAL'
);

-- Historia clínica
CREATE TYPE tooth_surface  AS ENUM ('MESIAL','DISTAL','OCCLUSAL','BUCCAL','LINGUAL','INCISAL');
CREATE TYPE tooth_status   AS ENUM (
    'HEALTHY','CARIES','FILLED','MISSING','EXTRACTED','IMPLANT',
    'CROWN','ROOT_CANAL','FRACTURE','OTHER'
);
CREATE TYPE treatment_phase_status AS ENUM ('PENDING','IN_PROGRESS','COMPLETED','CANCELLED');

-- Facturación
CREATE TYPE invoice_status   AS ENUM ('DRAFT','ISSUED','PARTIAL','PAID','OVERDUE','CANCELLED','VOID');
CREATE TYPE payment_method   AS ENUM (
    'CASH','CREDIT_CARD','DEBIT_CARD','BANK_TRANSFER',
    'NEQUI','DAVIPLATA','WOMPI','STRIPE','INSURANCE','OTHER'
);
CREATE TYPE payment_status   AS ENUM ('PENDING','PROCESSING','COMPLETED','FAILED','REFUNDED');
CREATE TYPE insurance_claim_status AS ENUM ('DRAFT','SUBMITTED','IN_REVIEW','APPROVED','REJECTED','PAID');
CREATE TYPE collection_activity_type AS ENUM (
    'EMAIL','SMS','WHATSAPP','CALL','VISIT','AI_OUTREACH','LEGAL_NOTICE'
);

-- Inventario
CREATE TYPE stock_movement_type AS ENUM (
    'PURCHASE_IN','TREATMENT_OUT','ADJUSTMENT','TRANSFER_IN',
    'TRANSFER_OUT','RETURN_TO_SUPPLIER','EXPIRY_WRITE_OFF','INITIAL_LOAD'
);
CREATE TYPE purchase_order_status AS ENUM (
    'DRAFT','PENDING_APPROVAL','APPROVED','SENT','PARTIALLY_RECEIVED',
    'FULLY_RECEIVED','CANCELLED'
);

-- Comunicaciones
CREATE TYPE notification_channel AS ENUM ('EMAIL','SMS','WHATSAPP','PUSH','IN_APP','VOICE');
CREATE TYPE notification_status  AS ENUM ('QUEUED','SENT','DELIVERED','READ','FAILED','BOUNCED');
CREATE TYPE message_direction    AS ENUM ('INBOUND','OUTBOUND');
CREATE TYPE inbox_status         AS ENUM ('NEW','IN_PROGRESS','RESOLVED','SPAM');
CREATE TYPE campaign_status      AS ENUM ('DRAFT','SCHEDULED','RUNNING','PAUSED','COMPLETED','CANCELLED');
CREATE TYPE campaign_type        AS ENUM ('ONE_TIME','RECURRING','TRIGGERED','AB_TEST');

-- Analytics
CREATE TYPE metric_period AS ENUM ('HOUR','DAY','WEEK','MONTH','QUARTER','YEAR');

-- AI Agents
CREATE TYPE agent_task_status AS ENUM ('PENDING','RUNNING','COMPLETED','FAILED','CANCELLED');
CREATE TYPE agent_type        AS ENUM (
    'SCHEDULER_BOT','COLLECTOR_BOT','DIAGNOSTIC_ASSIST',
    'INVENTORY_BOT','MARKETING_BOT','ANALYTICS_BOT'
);

-- Outbox / eventos
CREATE TYPE outbox_status AS ENUM ('PENDING','PROCESSING','PUBLISHED','FAILED','DEAD_LETTER');

-- ============================================================
-- 2. FUNCIONES DE UTILIDAD
-- ============================================================

-- Actualiza updated_at automáticamente
CREATE OR REPLACE FUNCTION fn_set_updated_at()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$;

-- Genera un slug a partir de texto
CREATE OR REPLACE FUNCTION fn_slugify(text)
RETURNS TEXT LANGUAGE sql STRICT IMMUTABLE AS $$
    SELECT lower(
        regexp_replace(
            unaccent($1),
            '[^a-z0-9]+', '-', 'gi'
        )
    );
$$;

-- Macro para aplicar trigger updated_at a cualquier tabla
CREATE OR REPLACE FUNCTION fn_create_updated_at_trigger(p_table TEXT)
RETURNS VOID LANGUAGE plpgsql AS $$
BEGIN
    EXECUTE format(
        'CREATE TRIGGER trg_%s_updated_at
         BEFORE UPDATE ON %I
         FOR EACH ROW EXECUTE FUNCTION fn_set_updated_at()',
        p_table, p_table
    );
END;
$$;

-- ============================================================
-- 3. MÓDULO: CLINIC (Tenant Root)
-- ============================================================

CREATE TABLE clinics (
    id                  UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    slug                VARCHAR(100) NOT NULL UNIQUE,
    name                VARCHAR(255) NOT NULL,
    legal_name          VARCHAR(255),
    tax_id              VARCHAR(50),                            -- NIT / RUT
    country_code        CHAR(2)     NOT NULL DEFAULT 'CO',
    timezone            VARCHAR(50) NOT NULL DEFAULT 'America/Bogota',
    locale              VARCHAR(10) NOT NULL DEFAULT 'es-CO',
    currency            CHAR(3)     NOT NULL DEFAULT 'COP',
    plan                clinic_plan NOT NULL DEFAULT 'FREE',
    plan_expires_at     TIMESTAMPTZ,
    stripe_customer_id  VARCHAR(100),
    stripe_subscription_id VARCHAR(100),
    status              clinic_status NOT NULL DEFAULT 'PENDING_SETUP',
    settings            JSONB NOT NULL DEFAULT '{}',            -- política cancelación, comisiones, etc.
    logo_url            TEXT,
    primary_color       CHAR(7),
    secondary_color     CHAR(7),
    onboarding_completed BOOLEAN NOT NULL DEFAULT FALSE,
    trial_ends_at       TIMESTAMPTZ,
    max_dentists        SMALLINT NOT NULL DEFAULT 1,
    max_patients_month  INT,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at          TIMESTAMPTZ
);
CREATE INDEX idx_clinics_status  ON clinics(status) WHERE deleted_at IS NULL;
CREATE INDEX idx_clinics_plan    ON clinics(plan)   WHERE deleted_at IS NULL;
SELECT fn_create_updated_at_trigger('clinics');

-- ============================================================
-- Sedes (Branches)
-- ============================================================
CREATE TABLE branches (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id   UUID        NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    name        VARCHAR(255) NOT NULL,
    address     TEXT        NOT NULL,
    city        VARCHAR(100) NOT NULL,
    state       VARCHAR(100),
    country_code CHAR(2)    NOT NULL DEFAULT 'CO',
    phone       VARCHAR(20),
    email       VARCHAR(255),
    timezone    VARCHAR(50),
    is_main     BOOLEAN     NOT NULL DEFAULT FALSE,
    is_active   BOOLEAN     NOT NULL DEFAULT TRUE,
    settings    JSONB       NOT NULL DEFAULT '{}',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at  TIMESTAMPTZ
);
CREATE INDEX idx_branches_clinic ON branches(clinic_id) WHERE deleted_at IS NULL;
SELECT fn_create_updated_at_trigger('branches');

-- ============================================================
-- Sillas / Boxes
-- ============================================================
CREATE TABLE chairs (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id   UUID        NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    branch_id   UUID        NOT NULL REFERENCES branches(id),
    name        VARCHAR(100) NOT NULL,
    description TEXT,
    specialties TEXT[],
    equipment   JSONB NOT NULL DEFAULT '{}',
    is_active   BOOLEAN     NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_chairs_branch ON chairs(branch_id) WHERE is_active;
SELECT fn_create_updated_at_trigger('chairs');

-- ============================================================
-- Usuarios
-- ============================================================
CREATE TABLE users (
    id              UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID         NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    branch_id       UUID         REFERENCES branches(id),
    email           VARCHAR(255) NOT NULL,
    phone           VARCHAR(20),
    password_hash   TEXT         NOT NULL,
    first_name      VARCHAR(100) NOT NULL,
    last_name       VARCHAR(100) NOT NULL,
    role            user_role    NOT NULL DEFAULT 'RECEPTIONIST',
    -- Datos específicos odontólogo
    license_number  VARCHAR(100),
    specialties     TEXT[],
    commission_rate DECIMAL(5,2) DEFAULT 0,
    color_calendar  CHAR(7),
    -- Seguridad
    totp_secret     TEXT,
    totp_enabled    BOOLEAN NOT NULL DEFAULT FALSE,
    backup_codes    TEXT[],
    failed_login_attempts SMALLINT NOT NULL DEFAULT 0,
    locked_until    TIMESTAMPTZ,
    -- Estado
    status          user_status  NOT NULL DEFAULT 'PENDING_VERIFICATION',
    email_verified  BOOLEAN      NOT NULL DEFAULT FALSE,
    last_login_at   TIMESTAMPTZ,
    last_login_ip   INET,
    -- Perfil
    avatar_url      TEXT,
    bio             TEXT,
    preferences     JSONB        NOT NULL DEFAULT '{}',
    -- Reset password
    reset_token     TEXT,
    reset_token_expires_at TIMESTAMPTZ,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    deleted_at      TIMESTAMPTZ,
    UNIQUE(email, clinic_id)
);
CREATE INDEX idx_users_clinic    ON users(clinic_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_users_email     ON users(email)     WHERE deleted_at IS NULL;
CREATE INDEX idx_users_role      ON users(clinic_id, role) WHERE deleted_at IS NULL;
SELECT fn_create_updated_at_trigger('users');

-- ============================================================
-- Permisos granulares
-- ============================================================
CREATE TABLE permissions (
    id          UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    code        VARCHAR(100) NOT NULL UNIQUE,  -- e.g. 'appointment:create'
    description TEXT
);

CREATE TABLE user_permissions (
    user_id       UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    permission_id UUID NOT NULL REFERENCES permissions(id) ON DELETE CASCADE,
    granted_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    granted_by    UUID REFERENCES users(id),
    PRIMARY KEY (user_id, permission_id)
);
CREATE INDEX idx_user_permissions_user ON user_permissions(user_id);

-- ============================================================
-- Horarios de atención por usuario/sede
-- ============================================================
CREATE TABLE work_schedules (
    id          UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id   UUID         NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    user_id     UUID         NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    branch_id   UUID         NOT NULL REFERENCES branches(id),
    day_of_week SMALLINT     NOT NULL CHECK (day_of_week BETWEEN 0 AND 6),  -- 0=domingo
    start_time  TIME         NOT NULL,
    end_time    TIME         NOT NULL,
    break_start TIME,
    break_end   TIME,
    slot_duration_minutes SMALLINT NOT NULL DEFAULT 30,
    is_active   BOOLEAN      NOT NULL DEFAULT TRUE,
    valid_from  DATE,
    valid_until DATE,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_schedule_hours CHECK (end_time > start_time)
);
CREATE INDEX idx_work_schedules_user   ON work_schedules(user_id, day_of_week) WHERE is_active;
CREATE INDEX idx_work_schedules_branch ON work_schedules(branch_id) WHERE is_active;
SELECT fn_create_updated_at_trigger('work_schedules');

-- Excepciones de horario (vacaciones, licencias, días festivos)
CREATE TABLE schedule_exceptions (
    id          UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id   UUID         NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    user_id     UUID         REFERENCES users(id) ON DELETE CASCADE,  -- NULL = toda la sede
    branch_id   UUID         REFERENCES branches(id),
    exception_date DATE      NOT NULL,
    is_full_day BOOLEAN      NOT NULL DEFAULT TRUE,
    start_time  TIME,
    end_time    TIME,
    reason      TEXT,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_schedule_exceptions_date ON schedule_exceptions(clinic_id, exception_date);

-- ============================================================
-- Catálogo de tratamientos / tarifario
-- ============================================================
CREATE TABLE treatment_catalog (
    id              UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID         NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    code            VARCHAR(50),
    name            VARCHAR(255) NOT NULL,
    description     TEXT,
    category        VARCHAR(100),
    default_price   DECIMAL(12,2) NOT NULL DEFAULT 0,
    duration_minutes SMALLINT    NOT NULL DEFAULT 30,
    requires_lab    BOOLEAN      NOT NULL DEFAULT FALSE,
    consumables     JSONB        NOT NULL DEFAULT '[]',  -- [{product_id, qty}]
    is_active       BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_treatment_catalog_clinic ON treatment_catalog(clinic_id) WHERE is_active;
SELECT fn_create_updated_at_trigger('treatment_catalog');

-- ============================================================
-- Plantillas de comunicación
-- ============================================================
CREATE TABLE communication_templates (
    id          UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id   UUID         NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    name        VARCHAR(255) NOT NULL,
    channel     notification_channel NOT NULL,
    event_type  VARCHAR(100) NOT NULL,  -- e.g. 'appointment_reminder_24h'
    subject     TEXT,                   -- email subject
    body        TEXT         NOT NULL,
    variables   TEXT[]       NOT NULL DEFAULT '{}',
    is_active   BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_comm_templates_clinic ON communication_templates(clinic_id, event_type) WHERE is_active;
SELECT fn_create_updated_at_trigger('communication_templates');

-- ============================================================
-- 4. MÓDULO: PATIENTS
-- ============================================================

CREATE TABLE patients (
    id                   UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id            UUID          NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    external_id          VARCHAR(100),
    -- Datos personales
    document_type        document_type,
    document_number      VARCHAR(50),
    first_name           VARCHAR(100)  NOT NULL,
    last_name            VARCHAR(100)  NOT NULL,
    date_of_birth        DATE,
    gender               gender_type,
    -- Contacto
    email                VARCHAR(255),
    phone                VARCHAR(20)   NOT NULL,
    phone_secondary      VARCHAR(20),
    address              TEXT,
    city                 VARCHAR(100),
    state                VARCHAR(100),
    country_code         CHAR(2)       NOT NULL DEFAULT 'CO',
    -- Emergencias
    emergency_contact    JSONB,        -- {name, phone, relationship}
    -- Historia médica (value object serializado)
    allergies            TEXT[],
    current_medications  TEXT[],
    medical_conditions   TEXT[],
    blood_type           VARCHAR(5),
    medical_notes        TEXT,
    -- Seguro
    insurance_provider   VARCHAR(255),
    insurance_policy_no  VARCHAR(100),
    insurance_expires_at DATE,
    insurance_coverage   JSONB,
    -- CRM / AI
    acquisition_source   VARCHAR(100),
    referred_by          UUID          REFERENCES patients(id),
    lifetime_value       DECIMAL(12,2) NOT NULL DEFAULT 0,
    churn_risk_score     DECIMAL(5,4)  NOT NULL DEFAULT 0 CHECK (churn_risk_score BETWEEN 0 AND 1),
    pltv_score           DECIMAL(12,2) NOT NULL DEFAULT 0,
    satisfaction_score   DECIMAL(3,2),
    no_show_count        SMALLINT      NOT NULL DEFAULT 0,
    cancellation_count   SMALLINT      NOT NULL DEFAULT 0,
    last_visit_at        TIMESTAMPTZ,
    next_visit_at        TIMESTAMPTZ,
    -- Estado
    status               patient_status NOT NULL DEFAULT 'ACTIVE',
    tags                 TEXT[],
    notes                TEXT,
    -- Consentimientos (Ley 1581 / GDPR)
    consent_data_at      TIMESTAMPTZ,
    consent_marketing    BOOLEAN       NOT NULL DEFAULT FALSE,
    consent_clinical     BOOLEAN       NOT NULL DEFAULT FALSE,
    -- Portal paciente
    portal_enabled       BOOLEAN       NOT NULL DEFAULT FALSE,
    portal_password_hash TEXT,
    portal_last_login_at TIMESTAMPTZ,
    -- Referido
    referral_code        VARCHAR(20)   UNIQUE,
    -- Timestamps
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
CREATE INDEX idx_patients_trgm_name  ON patients USING GIN(
    (first_name || ' ' || last_name) gin_trgm_ops
);
SELECT fn_create_updated_at_trigger('patients');

-- Contactos adicionales (tutores, apoderados)
CREATE TABLE patient_contacts (
    id              UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID    NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    patient_id      UUID    NOT NULL REFERENCES patients(id) ON DELETE CASCADE,
    relationship    VARCHAR(50) NOT NULL,   -- 'PARENT','GUARDIAN','SPOUSE','OTHER'
    first_name      VARCHAR(100) NOT NULL,
    last_name       VARCHAR(100) NOT NULL,
    phone           VARCHAR(20) NOT NULL,
    email           VARCHAR(255),
    is_legal_guardian BOOLEAN NOT NULL DEFAULT FALSE,
    is_primary      BOOLEAN NOT NULL DEFAULT FALSE,
    document_number VARCHAR(50),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_patient_contacts_patient ON patient_contacts(patient_id);

-- Consentimientos firmados
CREATE TABLE patient_consents (
    id              UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID    NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    patient_id      UUID    NOT NULL REFERENCES patients(id) ON DELETE CASCADE,
    consent_type    VARCHAR(100) NOT NULL,   -- 'DATA_PROCESSING','TREATMENT','MARKETING'
    template_text   TEXT    NOT NULL,
    signed_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    signed_ip       INET,
    signature_hash  TEXT,
    expires_at      TIMESTAMPTZ,
    revoked_at      TIMESTAMPTZ
);
CREATE INDEX idx_patient_consents_patient ON patient_consents(patient_id);

-- ============================================================
-- 5. MÓDULO: APPOINTMENTS
-- ============================================================

CREATE TABLE appointments (
    id                  UUID               PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id           UUID               NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    branch_id           UUID               NOT NULL REFERENCES branches(id),
    patient_id          UUID               NOT NULL REFERENCES patients(id),
    dentist_id          UUID               NOT NULL REFERENCES users(id),
    chair_id            UUID               REFERENCES chairs(id),
    treatment_ids       UUID[]             NOT NULL DEFAULT '{}',
    -- Tiempo
    status              appointment_status NOT NULL DEFAULT 'SCHEDULED',
    scheduled_at        TIMESTAMPTZ        NOT NULL,
    duration_minutes    SMALLINT           NOT NULL DEFAULT 30 CHECK (duration_minutes > 0),
    ends_at             TIMESTAMPTZ        NOT NULL,
    -- Origen
    source              booking_source     NOT NULL DEFAULT 'RECEPTIONIST',
    -- Notas
    notes               TEXT,
    internal_notes      TEXT,
    chief_complaint     TEXT,
    -- Tiempos operativos
    check_in_at         TIMESTAMPTZ,
    started_at          TIMESTAMPTZ,
    completed_at        TIMESTAMPTZ,
    -- Cancelación / no-show
    cancellation_reason TEXT,
    cancelled_by        UUID               REFERENCES users(id),
    cancelled_at        TIMESTAMPTZ,
    no_show_penalty     DECIMAL(10,2),
    no_show_penalty_invoiced BOOLEAN NOT NULL DEFAULT FALSE,
    -- Recordatorios (timestamps de envío real)
    reminder_72h_sent_at  TIMESTAMPTZ,
    reminder_24h_sent_at  TIMESTAMPTZ,
    reminder_2h_sent_at   TIMESTAMPTZ,
    confirmation_sent_at  TIMESTAMPTZ,
    confirmed_at          TIMESTAMPTZ,
    -- NPS post-visita
    nps_sent_at         TIMESTAMPTZ,
    nps_score           SMALLINT           CHECK (nps_score BETWEEN 0 AND 10),
    nps_comment         TEXT,
    -- Flags
    is_emergency        BOOLEAN            NOT NULL DEFAULT FALSE,
    is_first_visit      BOOLEAN            NOT NULL DEFAULT FALSE,
    is_recurring        BOOLEAN            NOT NULL DEFAULT FALSE,
    recurring_parent_id UUID               REFERENCES appointments(id),
    -- QR check-in
    checkin_token       VARCHAR(64)        UNIQUE,
    checkin_token_expires_at TIMESTAMPTZ,
    -- Metadata
    metadata            JSONB              NOT NULL DEFAULT '{}',
    created_by          UUID               REFERENCES users(id),
    created_at          TIMESTAMPTZ        NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ        NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_appointment_times CHECK (ends_at > scheduled_at)
);
CREATE INDEX idx_appt_clinic        ON appointments(clinic_id);
CREATE INDEX idx_appt_patient       ON appointments(patient_id);
CREATE INDEX idx_appt_dentist_date  ON appointments(dentist_id, scheduled_at);
CREATE INDEX idx_appt_branch_date   ON appointments(branch_id, scheduled_at);
CREATE INDEX idx_appt_clinic_date   ON appointments(clinic_id, scheduled_at);
CREATE INDEX idx_appt_status        ON appointments(clinic_id, status);
CREATE INDEX idx_appt_chair_date    ON appointments(chair_id, scheduled_at) WHERE chair_id IS NOT NULL;
-- Índice parcial para recordatorios pendientes
CREATE INDEX idx_appt_reminders     ON appointments(clinic_id, scheduled_at)
    WHERE status IN ('SCHEDULED','CONFIRMED')
      AND reminder_24h_sent_at IS NULL;
SELECT fn_create_updated_at_trigger('appointments');

-- Logs de recordatorios
CREATE TABLE appointment_reminders (
    id              UUID               PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID               NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    appointment_id  UUID               NOT NULL REFERENCES appointments(id) ON DELETE CASCADE,
    channel         notification_channel NOT NULL,
    type            VARCHAR(50)        NOT NULL, -- '72H','24H','2H','CONFIRMATION','NPS'
    status          notification_status NOT NULL DEFAULT 'QUEUED',
    sent_at         TIMESTAMPTZ,
    delivered_at    TIMESTAMPTZ,
    read_at         TIMESTAMPTZ,
    error_message   TEXT,
    external_id     VARCHAR(255),       -- ID del proveedor (Twilio, etc.)
    created_at      TIMESTAMPTZ        NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_reminders_appointment ON appointment_reminders(appointment_id);

-- Lista de espera
CREATE TABLE waitlist_entries (
    id              UUID               PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID               NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    branch_id       UUID               NOT NULL REFERENCES branches(id),
    patient_id      UUID               NOT NULL REFERENCES patients(id),
    dentist_id      UUID               REFERENCES users(id),
    treatment_id    UUID               REFERENCES treatment_catalog(id),
    preferred_dates DATERANGE,
    preferred_times JSONB,             -- [{day_of_week, start, end}]
    priority        SMALLINT           NOT NULL DEFAULT 5,
    notes           TEXT,
    notified_at     TIMESTAMPTZ,
    booked_at       TIMESTAMPTZ,
    expired_at      TIMESTAMPTZ,
    status          VARCHAR(20)        NOT NULL DEFAULT 'WAITING',
    created_at      TIMESTAMPTZ        NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ        NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_waitlist_clinic  ON waitlist_entries(clinic_id, status);
CREATE INDEX idx_waitlist_patient ON waitlist_entries(patient_id);
SELECT fn_create_updated_at_trigger('waitlist_entries');

-- ============================================================
-- 6. MÓDULO: CLINICAL (Historia Clínica Electrónica)
-- ============================================================

CREATE TABLE clinical_records (
    id              UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID    NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    patient_id      UUID    NOT NULL REFERENCES patients(id),
    appointment_id  UUID    REFERENCES appointments(id),
    dentist_id      UUID    NOT NULL REFERENCES users(id),
    -- Motivo y notas
    chief_complaint TEXT,
    clinical_notes  TEXT,
    -- Diagnóstico
    diagnosis_codes TEXT[],             -- CIE-10
    -- Signos vitales
    vitals          JSONB,              -- {bp, pulse, temp, weight, height, spo2}
    -- Odontograma serializado (estado actual)
    odontogram      JSONB NOT NULL DEFAULT '{}',
    -- Firma digital
    is_signed       BOOLEAN NOT NULL DEFAULT FALSE,
    signed_at       TIMESTAMPTZ,
    signed_by       UUID    REFERENCES users(id),
    signed_hash     TEXT,               -- SHA-256 del contenido
    -- AI
    ai_insights     JSONB,
    ai_summary      TEXT,
    -- Timestamps
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
    -- NOTE: append-only por política; solo se agregan evoluciones
);
CREATE INDEX idx_clinical_records_patient ON clinical_records(patient_id);
CREATE INDEX idx_clinical_records_clinic  ON clinical_records(clinic_id);
CREATE INDEX idx_clinical_records_appt    ON clinical_records(appointment_id);
SELECT fn_create_updated_at_trigger('clinical_records');

-- Evoluciones / notas adicionales (append-only)
CREATE TABLE clinical_record_evolutions (
    id                  UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id           UUID    NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    clinical_record_id  UUID    NOT NULL REFERENCES clinical_records(id),
    dentist_id          UUID    NOT NULL REFERENCES users(id),
    notes               TEXT    NOT NULL,
    odontogram_delta    JSONB,          -- cambios incrementales al odontograma
    vitals              JSONB,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
    -- No tiene updated_at — append-only
);
CREATE INDEX idx_evolutions_record ON clinical_record_evolutions(clinical_record_id);

-- Estado por diente (detalle del odontograma, normalizado)
CREATE TABLE odontogram_teeth (
    id                  UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id           UUID          NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    clinical_record_id  UUID          NOT NULL REFERENCES clinical_records(id),
    tooth_number        SMALLINT      NOT NULL CHECK (tooth_number BETWEEN 11 AND 85),
    tooth_status        tooth_status  NOT NULL DEFAULT 'HEALTHY',
    surfaces            JSONB         NOT NULL DEFAULT '{}',  -- {MESIAL: status, ...}
    notes               TEXT,
    recorded_at         TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    recorded_by         UUID          REFERENCES users(id),
    UNIQUE(clinical_record_id, tooth_number)
);
CREATE INDEX idx_odontogram_record ON odontogram_teeth(clinical_record_id);

-- Diagnósticos formales
CREATE TABLE diagnoses (
    id                  UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id           UUID    NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    clinical_record_id  UUID    NOT NULL REFERENCES clinical_records(id),
    tooth_number        SMALLINT,
    cie10_code          VARCHAR(20),
    description         TEXT    NOT NULL,
    severity            VARCHAR(20) DEFAULT 'MODERATE', -- MILD|MODERATE|SEVERE
    ai_suggested        BOOLEAN NOT NULL DEFAULT FALSE,
    confirmed_by        UUID    REFERENCES users(id),
    confirmed_at        TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_diagnoses_record ON diagnoses(clinical_record_id);

-- Planes de tratamiento
CREATE TABLE treatment_plans (
    id                  UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id           UUID    NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    patient_id          UUID    NOT NULL REFERENCES patients(id),
    clinical_record_id  UUID    REFERENCES clinical_records(id),
    dentist_id          UUID    NOT NULL REFERENCES users(id),
    title               VARCHAR(255) NOT NULL,
    description         TEXT,
    total_estimated     DECIMAL(12,2) NOT NULL DEFAULT 0,
    total_completed     DECIMAL(12,2) NOT NULL DEFAULT 0,
    status              VARCHAR(20) NOT NULL DEFAULT 'DRAFT',  -- DRAFT|ACTIVE|COMPLETED|CANCELLED
    approved_at         TIMESTAMPTZ,
    approved_by         UUID    REFERENCES users(id),
    completed_at        TIMESTAMPTZ,
    notes               TEXT,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_treatment_plans_patient ON treatment_plans(patient_id);
CREATE INDEX idx_treatment_plans_clinic  ON treatment_plans(clinic_id, status);
SELECT fn_create_updated_at_trigger('treatment_plans');

-- Fases del plan de tratamiento
CREATE TABLE treatment_plan_phases (
    id                  UUID                    PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id           UUID                    NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    treatment_plan_id   UUID                    NOT NULL REFERENCES treatment_plans(id) ON DELETE CASCADE,
    treatment_id        UUID                    REFERENCES treatment_catalog(id),
    name                VARCHAR(255)            NOT NULL,
    description         TEXT,
    tooth_number        SMALLINT,
    estimated_sessions  SMALLINT                NOT NULL DEFAULT 1,
    completed_sessions  SMALLINT                NOT NULL DEFAULT 0,
    price               DECIMAL(12,2)           NOT NULL DEFAULT 0,
    status              treatment_phase_status  NOT NULL DEFAULT 'PENDING',
    phase_order         SMALLINT                NOT NULL DEFAULT 1,
    scheduled_for       DATE,
    completed_at        TIMESTAMPTZ,
    appointment_id      UUID                    REFERENCES appointments(id),
    notes               TEXT,
    created_at          TIMESTAMPTZ             NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ             NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_tp_phases_plan ON treatment_plan_phases(treatment_plan_id);
SELECT fn_create_updated_at_trigger('treatment_plan_phases');

-- Prescripciones
CREATE TABLE prescriptions (
    id                  UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id           UUID    NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    clinical_record_id  UUID    NOT NULL REFERENCES clinical_records(id),
    dentist_id          UUID    NOT NULL REFERENCES users(id),
    patient_id          UUID    NOT NULL REFERENCES patients(id),
    drug_name           VARCHAR(255) NOT NULL,
    dosage              VARCHAR(100) NOT NULL,
    frequency           VARCHAR(100) NOT NULL,
    duration            VARCHAR(100),
    instructions        TEXT,
    is_controlled       BOOLEAN NOT NULL DEFAULT FALSE,
    allergy_checked     BOOLEAN NOT NULL DEFAULT FALSE,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_prescriptions_record  ON prescriptions(clinical_record_id);
CREATE INDEX idx_prescriptions_patient ON prescriptions(patient_id);

-- Adjuntos clínicos (radiografías, fotos)
CREATE TABLE clinical_attachments (
    id                  UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id           UUID    NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    clinical_record_id  UUID    NOT NULL REFERENCES clinical_records(id),
    appointment_id      UUID    REFERENCES appointments(id),
    dentist_id          UUID    NOT NULL REFERENCES users(id),
    file_type           VARCHAR(50) NOT NULL, -- 'XRAY','PHOTO','DOCUMENT','VIDEO'
    mime_type           VARCHAR(100) NOT NULL,
    file_name           VARCHAR(255) NOT NULL,
    storage_key         TEXT    NOT NULL,     -- MinIO/S3 key
    file_size_bytes     BIGINT,
    tooth_number        SMALLINT,
    notes               TEXT,
    ai_analysis         JSONB,               -- resultados del DiagnosticAssist
    is_encrypted        BOOLEAN NOT NULL DEFAULT TRUE,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_clinical_attachments_record  ON clinical_attachments(clinical_record_id);
CREATE INDEX idx_clinical_attachments_patient ON clinical_attachments(clinic_id);

-- Embeddings para búsqueda semántica (pgvector)
CREATE TABLE clinical_embeddings (
    id                  UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id           UUID    NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    clinical_record_id  UUID    NOT NULL REFERENCES clinical_records(id) ON DELETE CASCADE,
    patient_id          UUID    NOT NULL REFERENCES patients(id),
    embedding           vector(1536),  -- text-embedding-3-large
    content_hash        VARCHAR(64),
    model_version       VARCHAR(50),
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_clinical_embeddings_vec    ON clinical_embeddings USING ivfflat(embedding vector_cosine_ops);
CREATE INDEX idx_clinical_embeddings_clinic ON clinical_embeddings(clinic_id);

-- ============================================================
-- 7. MÓDULO: BILLING (Facturación y Cobros)
-- ============================================================

CREATE TABLE invoices (
    id                      UUID            PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id               UUID            NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    patient_id              UUID            NOT NULL REFERENCES patients(id),
    appointment_id          UUID            REFERENCES appointments(id),
    treatment_plan_id       UUID            REFERENCES treatment_plans(id),
    number                  VARCHAR(50)     NOT NULL,
    status                  invoice_status  NOT NULL DEFAULT 'DRAFT',
    -- Montos
    subtotal                DECIMAL(12,2)   NOT NULL DEFAULT 0,
    discount_total          DECIMAL(12,2)   NOT NULL DEFAULT 0,
    tax_total               DECIMAL(12,2)   NOT NULL DEFAULT 0,
    total                   DECIMAL(12,2)   NOT NULL DEFAULT 0,
    paid_amount             DECIMAL(12,2)   NOT NULL DEFAULT 0,
    balance_due             DECIMAL(12,2)   GENERATED ALWAYS AS (total - paid_amount) STORED,
    currency                CHAR(3)         NOT NULL DEFAULT 'COP',
    -- Fechas
    issued_at               TIMESTAMPTZ,
    due_date                DATE            NOT NULL,
    -- Facturación electrónica (DIAN)
    electronic_invoice_id   VARCHAR(100),
    electronic_cufe         VARCHAR(255),
    electronic_qr_code      TEXT,
    electronic_status       VARCHAR(30),
    electronic_sent_at      TIMESTAMPTZ,
    -- Notas
    notes                   TEXT,
    internal_notes          TEXT,
    -- Cobros
    last_collection_attempt TIMESTAMPTZ,
    collection_attempts     SMALLINT        NOT NULL DEFAULT 0,
    -- Metadata
    metadata                JSONB           NOT NULL DEFAULT '{}',
    created_by              UUID            REFERENCES users(id),
    created_at              TIMESTAMPTZ     NOT NULL DEFAULT NOW(),
    updated_at              TIMESTAMPTZ     NOT NULL DEFAULT NOW(),
    UNIQUE(clinic_id, number)
);
CREATE INDEX idx_invoices_clinic   ON invoices(clinic_id);
CREATE INDEX idx_invoices_patient  ON invoices(patient_id);
CREATE INDEX idx_invoices_status   ON invoices(clinic_id, status);
CREATE INDEX idx_invoices_due      ON invoices(clinic_id, due_date)
    WHERE status NOT IN ('PAID','CANCELLED','VOID');
CREATE INDEX idx_invoices_overdue  ON invoices(clinic_id, due_date, balance_due)
    WHERE status = 'OVERDUE';
SELECT fn_create_updated_at_trigger('invoices');

-- Ítems de factura
CREATE TABLE invoice_items (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID        NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    invoice_id      UUID        NOT NULL REFERENCES invoices(id) ON DELETE CASCADE,
    treatment_id    UUID        REFERENCES treatment_catalog(id),
    description     VARCHAR(500) NOT NULL,
    quantity        SMALLINT    NOT NULL DEFAULT 1,
    unit_price      DECIMAL(12,2) NOT NULL,
    discount_pct    DECIMAL(5,2) NOT NULL DEFAULT 0,
    discount_amount DECIMAL(12,2) NOT NULL DEFAULT 0,
    tax_pct         DECIMAL(5,2) NOT NULL DEFAULT 0,
    tax_amount      DECIMAL(12,2) NOT NULL DEFAULT 0,
    subtotal        DECIMAL(12,2) GENERATED ALWAYS AS (quantity * unit_price) STORED,
    total           DECIMAL(12,2) NOT NULL,
    tooth_number    SMALLINT,
    dentist_id      UUID        REFERENCES users(id),
    commission_pct  DECIMAL(5,2) NOT NULL DEFAULT 0,
    commission_amount DECIMAL(12,2) NOT NULL DEFAULT 0,
    sort_order      SMALLINT    NOT NULL DEFAULT 0
);
CREATE INDEX idx_invoice_items_invoice ON invoice_items(invoice_id);

-- Pagos
CREATE TABLE payments (
    id                  UUID            PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id           UUID            NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    invoice_id          UUID            NOT NULL REFERENCES invoices(id),
    patient_id          UUID            NOT NULL REFERENCES patients(id),
    amount              DECIMAL(12,2)   NOT NULL CHECK (amount > 0),
    currency            CHAR(3)         NOT NULL DEFAULT 'COP',
    method              payment_method  NOT NULL,
    status              payment_status  NOT NULL DEFAULT 'PENDING',
    -- PSP datos
    psp_provider        VARCHAR(50),    -- 'STRIPE','WOMPI','MANUAL'
    psp_transaction_id  VARCHAR(255),
    psp_reference       VARCHAR(255),
    psp_response        JSONB,
    -- Autorización
    authorization_code  VARCHAR(100),
    receipt_url         TEXT,
    -- Cuota (si es plan de pagos)
    installment_id      UUID,           -- FK definida más adelante
    -- Timestamps
    processed_at        TIMESTAMPTZ,
    failed_at           TIMESTAMPTZ,
    refunded_at         TIMESTAMPTZ,
    refunded_amount     DECIMAL(12,2)   NOT NULL DEFAULT 0,
    refund_reason       TEXT,
    notes               TEXT,
    received_by         UUID            REFERENCES users(id),
    created_at          TIMESTAMPTZ     NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ     NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_payments_invoice   ON payments(invoice_id);
CREATE INDEX idx_payments_patient   ON payments(patient_id);
CREATE INDEX idx_payments_clinic    ON payments(clinic_id, status);
CREATE INDEX idx_payments_psp       ON payments(psp_transaction_id) WHERE psp_transaction_id IS NOT NULL;
SELECT fn_create_updated_at_trigger('payments');

-- Planes de pago / cuotas
CREATE TABLE payment_plans (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID        NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    invoice_id      UUID        NOT NULL REFERENCES invoices(id),
    patient_id      UUID        NOT NULL REFERENCES patients(id),
    total_amount    DECIMAL(12,2) NOT NULL,
    installments    SMALLINT    NOT NULL CHECK (installments > 1),
    installment_amount DECIMAL(12,2) NOT NULL,
    frequency       VARCHAR(20) NOT NULL DEFAULT 'MONTHLY', -- WEEKLY|BIWEEKLY|MONTHLY
    first_due_date  DATE        NOT NULL,
    auto_charge     BOOLEAN     NOT NULL DEFAULT FALSE,
    payment_token   TEXT,                   -- token de tarjeta guardado
    status          VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
    completed_at    TIMESTAMPTZ,
    cancelled_at    TIMESTAMPTZ,
    notes           TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_payment_plans_invoice  ON payment_plans(invoice_id);
CREATE INDEX idx_payment_plans_patient  ON payment_plans(patient_id);
SELECT fn_create_updated_at_trigger('payment_plans');

-- Cuotas individuales
CREATE TABLE payment_plan_installments (
    id              UUID            PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID            NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    payment_plan_id UUID            NOT NULL REFERENCES payment_plans(id) ON DELETE CASCADE,
    installment_no  SMALLINT        NOT NULL,
    due_date        DATE            NOT NULL,
    amount          DECIMAL(12,2)   NOT NULL,
    status          payment_status  NOT NULL DEFAULT 'PENDING',
    payment_id      UUID            REFERENCES payments(id),
    paid_at         TIMESTAMPTZ,
    created_at      TIMESTAMPTZ     NOT NULL DEFAULT NOW()
);
-- Actualizar FK en payments.installment_id
ALTER TABLE payments ADD CONSTRAINT fk_payments_installment
    FOREIGN KEY (installment_id) REFERENCES payment_plan_installments(id);
CREATE INDEX idx_installments_plan ON payment_plan_installments(payment_plan_id);
CREATE INDEX idx_installments_due  ON payment_plan_installments(clinic_id, due_date)
    WHERE status = 'PENDING';

-- Reclamaciones de seguro
CREATE TABLE insurance_claims (
    id              UUID                    PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID                    NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    invoice_id      UUID                    NOT NULL REFERENCES invoices(id),
    patient_id      UUID                    NOT NULL REFERENCES patients(id),
    provider_name   VARCHAR(255)            NOT NULL,
    policy_number   VARCHAR(100)            NOT NULL,
    authorization_no VARCHAR(100),
    claimed_amount  DECIMAL(12,2)           NOT NULL,
    approved_amount DECIMAL(12,2),
    status          insurance_claim_status  NOT NULL DEFAULT 'DRAFT',
    submitted_at    TIMESTAMPTZ,
    response_at     TIMESTAMPTZ,
    paid_at         TIMESTAMPTZ,
    rejection_reason TEXT,
    documents       JSONB NOT NULL DEFAULT '[]',  -- [{key, name, type}]
    notes           TEXT,
    created_at      TIMESTAMPTZ             NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ             NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_insurance_claims_invoice  ON insurance_claims(invoice_id);
CREATE INDEX idx_insurance_claims_clinic   ON insurance_claims(clinic_id, status);
SELECT fn_create_updated_at_trigger('insurance_claims');

-- Actividades de cobranza (CollectorBot + manual)
CREATE TABLE collection_activities (
    id              UUID                        PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID                        NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    invoice_id      UUID                        NOT NULL REFERENCES invoices(id),
    patient_id      UUID                        NOT NULL REFERENCES patients(id),
    type            collection_activity_type    NOT NULL,
    channel         notification_channel,
    subject         VARCHAR(255),
    body            TEXT,
    status          notification_status         NOT NULL DEFAULT 'QUEUED',
    ai_generated    BOOLEAN                     NOT NULL DEFAULT FALSE,
    performed_by    UUID                        REFERENCES users(id),   -- NULL = AI
    performed_at    TIMESTAMPTZ                 NOT NULL DEFAULT NOW(),
    response        TEXT,
    response_at     TIMESTAMPTZ,
    external_id     VARCHAR(255),
    created_at      TIMESTAMPTZ                 NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_collection_invoice ON collection_activities(invoice_id);
CREATE INDEX idx_collection_clinic  ON collection_activities(clinic_id);

-- ============================================================
-- 8. MÓDULO: INVENTORY
-- ============================================================

CREATE TABLE suppliers (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID        NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    name            VARCHAR(255) NOT NULL,
    legal_name      VARCHAR(255),
    tax_id          VARCHAR(50),
    contact_name    VARCHAR(255),
    email           VARCHAR(255),
    phone           VARCHAR(20),
    address         TEXT,
    city            VARCHAR(100),
    country_code    CHAR(2) NOT NULL DEFAULT 'CO',
    payment_terms   VARCHAR(100),   -- '30 days','15 days','COD'
    lead_time_days  SMALLINT NOT NULL DEFAULT 7,
    rating          DECIMAL(3,2),   -- 1-5
    notes           TEXT,
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at      TIMESTAMPTZ
);
CREATE INDEX idx_suppliers_clinic ON suppliers(clinic_id) WHERE deleted_at IS NULL AND is_active;
SELECT fn_create_updated_at_trigger('suppliers');

CREATE TABLE products (
    id                  UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id           UUID        NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    supplier_id         UUID        REFERENCES suppliers(id),
    sku                 VARCHAR(100),
    barcode             VARCHAR(100),
    name                VARCHAR(255) NOT NULL,
    description         TEXT,
    category            VARCHAR(100),
    unit_of_measure     VARCHAR(30) NOT NULL DEFAULT 'UNIT',  -- UNIT|BOX|ML|GR
    unit_cost           DECIMAL(12,2) NOT NULL DEFAULT 0,
    -- Umbrales de stock
    min_stock           DECIMAL(12,3) NOT NULL DEFAULT 0,
    max_stock           DECIMAL(12,3),
    reorder_point       DECIMAL(12,3) NOT NULL DEFAULT 0,
    reorder_qty         DECIMAL(12,3),
    -- Control
    requires_lot        BOOLEAN NOT NULL DEFAULT FALSE,
    requires_expiry     BOOLEAN NOT NULL DEFAULT FALSE,
    is_critical         BOOLEAN NOT NULL DEFAULT FALSE,
    is_active           BOOLEAN NOT NULL DEFAULT TRUE,
    notes               TEXT,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at          TIMESTAMPTZ,
    UNIQUE(clinic_id, sku)
);
CREATE INDEX idx_products_clinic   ON products(clinic_id) WHERE deleted_at IS NULL AND is_active;
CREATE INDEX idx_products_barcode  ON products(clinic_id, barcode) WHERE barcode IS NOT NULL;
SELECT fn_create_updated_at_trigger('products');

-- Ubicaciones de almacén
CREATE TABLE stock_locations (
    id          UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id   UUID    NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    branch_id   UUID    NOT NULL REFERENCES branches(id),
    name        VARCHAR(100) NOT NULL,
    description TEXT,
    is_active   BOOLEAN NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_stock_locations_branch ON stock_locations(branch_id) WHERE is_active;

-- Stock actual por ubicación
CREATE TABLE stock_levels (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID        NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    product_id      UUID        NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    location_id     UUID        NOT NULL REFERENCES stock_locations(id),
    quantity        DECIMAL(12,3) NOT NULL DEFAULT 0,
    reserved_qty    DECIMAL(12,3) NOT NULL DEFAULT 0,
    available_qty   DECIMAL(12,3) GENERATED ALWAYS AS (quantity - reserved_qty) STORED,
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(product_id, location_id)
);
CREATE INDEX idx_stock_levels_product  ON stock_levels(product_id);
CREATE INDEX idx_stock_levels_location ON stock_levels(location_id);

-- Movimientos de inventario (ledger)
CREATE TABLE stock_movements (
    id              UUID                PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID                NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    product_id      UUID                NOT NULL REFERENCES products(id),
    location_id     UUID                NOT NULL REFERENCES stock_locations(id),
    movement_type   stock_movement_type NOT NULL,
    quantity        DECIMAL(12,3)       NOT NULL,     -- positivo=entrada, negativo=salida
    unit_cost       DECIMAL(12,2)       NOT NULL DEFAULT 0,
    lot_number      VARCHAR(100),
    expiry_date     DATE,
    -- Referencia origen
    reference_type  VARCHAR(50),        -- 'APPOINTMENT','PURCHASE_ORDER','ADJUSTMENT'
    reference_id    UUID,
    appointment_id  UUID                REFERENCES appointments(id),
    purchase_order_id UUID,             -- FK definida más adelante
    -- Responsable
    performed_by    UUID                REFERENCES users(id),
    notes           TEXT,
    created_at      TIMESTAMPTZ         NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_stock_movements_product  ON stock_movements(product_id);
CREATE INDEX idx_stock_movements_clinic   ON stock_movements(clinic_id);
CREATE INDEX idx_stock_movements_date     ON stock_movements(clinic_id, created_at);

-- Órdenes de compra
CREATE TABLE purchase_orders (
    id              UUID                    PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID                    NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    branch_id       UUID                    NOT NULL REFERENCES branches(id),
    supplier_id     UUID                    NOT NULL REFERENCES suppliers(id),
    po_number       VARCHAR(50)             NOT NULL,
    status          purchase_order_status   NOT NULL DEFAULT 'DRAFT',
    subtotal        DECIMAL(12,2)           NOT NULL DEFAULT 0,
    tax_total       DECIMAL(12,2)           NOT NULL DEFAULT 0,
    total           DECIMAL(12,2)           NOT NULL DEFAULT 0,
    currency        CHAR(3)                 NOT NULL DEFAULT 'COP',
    expected_date   DATE,
    received_date   DATE,
    ai_generated    BOOLEAN                 NOT NULL DEFAULT FALSE,
    notes           TEXT,
    approved_by     UUID                    REFERENCES users(id),
    approved_at     TIMESTAMPTZ,
    rejection_reason TEXT,
    created_by      UUID                    REFERENCES users(id),
    created_at      TIMESTAMPTZ             NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ             NOT NULL DEFAULT NOW(),
    UNIQUE(clinic_id, po_number)
);
CREATE INDEX idx_po_clinic    ON purchase_orders(clinic_id, status);
CREATE INDEX idx_po_supplier  ON purchase_orders(supplier_id);
SELECT fn_create_updated_at_trigger('purchase_orders');

-- Actualizar FK en stock_movements
ALTER TABLE stock_movements ADD CONSTRAINT fk_stock_movements_po
    FOREIGN KEY (purchase_order_id) REFERENCES purchase_orders(id);

CREATE TABLE purchase_order_items (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID        NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    purchase_order_id UUID      NOT NULL REFERENCES purchase_orders(id) ON DELETE CASCADE,
    product_id      UUID        NOT NULL REFERENCES products(id),
    quantity_ordered DECIMAL(12,3) NOT NULL,
    quantity_received DECIMAL(12,3) NOT NULL DEFAULT 0,
    unit_cost       DECIMAL(12,2) NOT NULL,
    tax_pct         DECIMAL(5,2) NOT NULL DEFAULT 0,
    total           DECIMAL(12,2) NOT NULL,
    lot_number      VARCHAR(100),
    expiry_date     DATE,
    notes           TEXT
);
CREATE INDEX idx_po_items_order ON purchase_order_items(purchase_order_id);

-- ============================================================
-- 9. MÓDULO: MARKETING & CRM
-- ============================================================

-- Segmentos dinámicos de pacientes
CREATE TABLE patient_segments (
    id              UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID    NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    name            VARCHAR(255) NOT NULL,
    description     TEXT,
    criteria        JSONB   NOT NULL DEFAULT '{}',  -- filtros serializados
    patient_count   INT     NOT NULL DEFAULT 0,
    last_computed_at TIMESTAMPTZ,
    is_dynamic      BOOLEAN NOT NULL DEFAULT TRUE,
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,
    created_by      UUID    REFERENCES users(id),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_segments_clinic ON patient_segments(clinic_id) WHERE is_active;
SELECT fn_create_updated_at_trigger('patient_segments');

-- Miembros del segmento (materializado)
CREATE TABLE patient_segment_members (
    segment_id  UUID NOT NULL REFERENCES patient_segments(id) ON DELETE CASCADE,
    patient_id  UUID NOT NULL REFERENCES patients(id) ON DELETE CASCADE,
    added_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (segment_id, patient_id)
);
CREATE INDEX idx_segment_members_patient ON patient_segment_members(patient_id);

-- Campañas de marketing
CREATE TABLE campaigns (
    id              UUID            PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID            NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    name            VARCHAR(255)    NOT NULL,
    description     TEXT,
    type            campaign_type   NOT NULL DEFAULT 'ONE_TIME',
    status          campaign_status NOT NULL DEFAULT 'DRAFT',
    channel         notification_channel NOT NULL,
    segment_id      UUID            REFERENCES patient_segments(id),
    template_id     UUID            REFERENCES communication_templates(id),
    subject         TEXT,
    body            TEXT            NOT NULL,
    -- Métricas
    sent_count      INT             NOT NULL DEFAULT 0,
    delivered_count INT             NOT NULL DEFAULT 0,
    opened_count    INT             NOT NULL DEFAULT 0,
    clicked_count   INT             NOT NULL DEFAULT 0,
    converted_count INT             NOT NULL DEFAULT 0,
    unsubscribed_count INT          NOT NULL DEFAULT 0,
    -- Programación
    scheduled_at    TIMESTAMPTZ,
    started_at      TIMESTAMPTZ,
    completed_at    TIMESTAMPTZ,
    -- A/B test
    ab_variant      CHAR(1),
    ab_parent_id    UUID            REFERENCES campaigns(id),
    -- Creación
    ai_generated    BOOLEAN         NOT NULL DEFAULT FALSE,
    created_by      UUID            REFERENCES users(id),
    created_at      TIMESTAMPTZ     NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ     NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_campaigns_clinic  ON campaigns(clinic_id, status);
CREATE INDEX idx_campaigns_sched   ON campaigns(scheduled_at) WHERE status = 'SCHEDULED';
SELECT fn_create_updated_at_trigger('campaigns');

-- Envíos individuales de campaña
CREATE TABLE campaign_sends (
    id              UUID                PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID                NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    campaign_id     UUID                NOT NULL REFERENCES campaigns(id) ON DELETE CASCADE,
    patient_id      UUID                NOT NULL REFERENCES patients(id),
    channel         notification_channel NOT NULL,
    status          notification_status NOT NULL DEFAULT 'QUEUED',
    sent_at         TIMESTAMPTZ,
    delivered_at    TIMESTAMPTZ,
    opened_at       TIMESTAMPTZ,
    clicked_at      TIMESTAMPTZ,
    converted_at    TIMESTAMPTZ,
    bounced_at      TIMESTAMPTZ,
    external_id     VARCHAR(255),
    error_message   TEXT,
    created_at      TIMESTAMPTZ         NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_campaign_sends_campaign ON campaign_sends(campaign_id);
CREATE INDEX idx_campaign_sends_patient  ON campaign_sends(patient_id);

-- Programa de referidos
CREATE TABLE referral_codes (
    id              UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID    NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    patient_id      UUID    NOT NULL REFERENCES patients(id) UNIQUE,
    code            VARCHAR(20) NOT NULL,
    uses_count      INT     NOT NULL DEFAULT 0,
    reward_type     VARCHAR(50),
    reward_value    DECIMAL(10,2),
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,
    expires_at      TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(clinic_id, code)
);
CREATE INDEX idx_referral_codes_clinic ON referral_codes(clinic_id) WHERE is_active;

-- Conversiones de referidos
CREATE TABLE referral_conversions (
    id              UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID    NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    referral_code_id UUID   NOT NULL REFERENCES referral_codes(id),
    referrer_patient_id UUID NOT NULL REFERENCES patients(id),
    referred_patient_id UUID NOT NULL REFERENCES patients(id),
    first_payment_id UUID   REFERENCES payments(id),
    reward_applied  BOOLEAN NOT NULL DEFAULT FALSE,
    reward_applied_at TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_referral_conversions_referrer ON referral_conversions(referrer_patient_id);

-- Bandeja de entrada unificada
CREATE TABLE message_threads (
    id              UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID    NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    patient_id      UUID    REFERENCES patients(id),
    channel         notification_channel NOT NULL,
    channel_contact VARCHAR(255) NOT NULL,  -- número de teléfono, email, etc.
    status          inbox_status NOT NULL DEFAULT 'NEW',
    assigned_to     UUID    REFERENCES users(id),
    last_message_at TIMESTAMPTZ,
    last_message_preview TEXT,
    unread_count    SMALLINT NOT NULL DEFAULT 0,
    tags            TEXT[],
    notes           TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_threads_clinic  ON message_threads(clinic_id, status);
CREATE INDEX idx_threads_patient ON message_threads(patient_id);
SELECT fn_create_updated_at_trigger('message_threads');

CREATE TABLE messages (
    id              UUID                PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID                NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    thread_id       UUID                NOT NULL REFERENCES message_threads(id) ON DELETE CASCADE,
    direction       message_direction   NOT NULL,
    body            TEXT                NOT NULL,
    channel         notification_channel NOT NULL,
    status          notification_status NOT NULL DEFAULT 'SENT',
    sender_user_id  UUID                REFERENCES users(id),   -- NULL = AI o paciente
    sender_patient_id UUID              REFERENCES patients(id),
    is_ai_generated BOOLEAN             NOT NULL DEFAULT FALSE,
    external_id     VARCHAR(255),
    attachments     JSONB               NOT NULL DEFAULT '[]',
    sent_at         TIMESTAMPTZ,
    delivered_at    TIMESTAMPTZ,
    read_at         TIMESTAMPTZ,
    created_at      TIMESTAMPTZ         NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_messages_thread  ON messages(thread_id, created_at);
CREATE INDEX idx_messages_clinic  ON messages(clinic_id, created_at);

-- Encuestas NPS y satisfacción
CREATE TABLE nps_surveys (
    id              UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID    NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    appointment_id  UUID    NOT NULL REFERENCES appointments(id),
    patient_id      UUID    NOT NULL REFERENCES patients(id),
    dentist_id      UUID    REFERENCES users(id),
    channel         notification_channel NOT NULL DEFAULT 'WHATSAPP',
    score           SMALLINT CHECK (score BETWEEN 0 AND 10),
    category        VARCHAR(20) GENERATED ALWAYS AS (
        CASE
            WHEN score >= 9  THEN 'PROMOTER'
            WHEN score >= 7  THEN 'PASSIVE'
            WHEN score IS NOT NULL THEN 'DETRACTOR'
        END
    ) STORED,
    comment         TEXT,
    sent_at         TIMESTAMPTZ NOT NULL,
    responded_at    TIMESTAMPTZ,
    alert_sent      BOOLEAN     NOT NULL DEFAULT FALSE,   -- para detractores
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_nps_clinic   ON nps_surveys(clinic_id, sent_at);
CREATE INDEX idx_nps_patient  ON nps_surveys(patient_id);
CREATE INDEX idx_nps_detract  ON nps_surveys(clinic_id) WHERE category = 'DETRACTOR' AND alert_sent = FALSE;

-- ============================================================
-- 10. MÓDULO: ANALYTICS
-- ============================================================

-- Snapshots periódicos de métricas
CREATE TABLE metric_snapshots (
    id              UUID            PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID            NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    branch_id       UUID            REFERENCES branches(id),
    period          metric_period   NOT NULL,
    period_start    TIMESTAMPTZ     NOT NULL,
    period_end      TIMESTAMPTZ     NOT NULL,
    -- Citas
    appointments_total      INT NOT NULL DEFAULT 0,
    appointments_completed  INT NOT NULL DEFAULT 0,
    appointments_cancelled  INT NOT NULL DEFAULT 0,
    appointments_no_show    INT NOT NULL DEFAULT 0,
    chair_occupancy_pct     DECIMAL(5,2),
    -- Pacientes
    patients_new            INT NOT NULL DEFAULT 0,
    patients_returning      INT NOT NULL DEFAULT 0,
    patients_reactivated    INT NOT NULL DEFAULT 0,
    -- Facturación
    revenue_total           DECIMAL(14,2) NOT NULL DEFAULT 0,
    revenue_collected       DECIMAL(14,2) NOT NULL DEFAULT 0,
    invoices_issued         INT NOT NULL DEFAULT 0,
    invoices_overdue        INT NOT NULL DEFAULT 0,
    overdue_amount          DECIMAL(14,2) NOT NULL DEFAULT 0,
    avg_ticket              DECIMAL(12,2),
    -- Cobros
    dso_days                DECIMAL(5,1),  -- Days Sales Outstanding
    collection_rate_pct     DECIMAL(5,2),
    -- NPS
    nps_responses           INT NOT NULL DEFAULT 0,
    nps_score               DECIMAL(5,2),
    -- Inventario
    stockout_events         SMALLINT NOT NULL DEFAULT 0,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(clinic_id, period, period_start, COALESCE(branch_id, '00000000-0000-0000-0000-000000000000'::UUID))
);
CREATE INDEX idx_metric_snapshots_clinic ON metric_snapshots(clinic_id, period, period_start);

-- Objetivos / KPI targets
CREATE TABLE kpi_targets (
    id              UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID    NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    metric_name     VARCHAR(100) NOT NULL,
    period          metric_period NOT NULL,
    target_value    DECIMAL(14,2) NOT NULL,
    period_start    DATE    NOT NULL,
    period_end      DATE    NOT NULL,
    created_by      UUID    REFERENCES users(id),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(clinic_id, metric_name, period_start)
);

-- Resúmenes diarios (desnormalizados para dashboard rápido)
CREATE TABLE daily_summaries (
    id              UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID    NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    branch_id       UUID    REFERENCES branches(id),
    summary_date    DATE    NOT NULL,
    -- Citas del día
    appts_scheduled     INT NOT NULL DEFAULT 0,
    appts_confirmed     INT NOT NULL DEFAULT 0,
    appts_completed     INT NOT NULL DEFAULT 0,
    appts_no_show       INT NOT NULL DEFAULT 0,
    appts_cancelled     INT NOT NULL DEFAULT 0,
    -- Facturación del día
    revenue_generated   DECIMAL(12,2) NOT NULL DEFAULT 0,
    revenue_collected   DECIMAL(12,2) NOT NULL DEFAULT 0,
    invoices_issued     INT NOT NULL DEFAULT 0,
    -- Pacientes
    new_patients        INT NOT NULL DEFAULT 0,
    -- Inventario
    low_stock_count     INT NOT NULL DEFAULT 0,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(clinic_id, summary_date, COALESCE(branch_id, '00000000-0000-0000-0000-000000000000'::UUID))
);
CREATE INDEX idx_daily_summaries_clinic ON daily_summaries(clinic_id, summary_date);
SELECT fn_create_updated_at_trigger('daily_summaries');

-- ============================================================
-- 11. MÓDULO: AI AGENTS
-- ============================================================

CREATE TABLE ai_agent_tasks (
    id              UUID            PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID            NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    agent_type      agent_type      NOT NULL,
    status          agent_task_status NOT NULL DEFAULT 'PENDING',
    -- Input / output
    input_data      JSONB           NOT NULL DEFAULT '{}',
    output_data     JSONB,
    tool_calls      JSONB,          -- OpenAI function calls history
    -- Referencia a entidad
    reference_type  VARCHAR(50),
    reference_id    UUID,
    -- Ejecución
    model_used      VARCHAR(100),
    tokens_input    INT,
    tokens_output   INT,
    cost_usd        DECIMAL(10,6),
    started_at      TIMESTAMPTZ,
    completed_at    TIMESTAMPTZ,
    failed_at       TIMESTAMPTZ,
    error_message   TEXT,
    retry_count     SMALLINT        NOT NULL DEFAULT 0,
    -- Trazabilidad
    triggered_by    VARCHAR(100),   -- 'CRON','EVENT','USER','WEBHOOK'
    triggered_by_user UUID          REFERENCES users(id),
    created_at      TIMESTAMPTZ     NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_ai_tasks_clinic  ON ai_agent_tasks(clinic_id, status);
CREATE INDEX idx_ai_tasks_type    ON ai_agent_tasks(clinic_id, agent_type);
CREATE INDEX idx_ai_tasks_pending ON ai_agent_tasks(status, created_at)
    WHERE status IN ('PENDING','RUNNING');

-- Conversaciones del SchedulerBot / chatbot
CREATE TABLE ai_conversations (
    id              UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID    NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    patient_id      UUID    REFERENCES patients(id),
    agent_type      agent_type NOT NULL,
    channel         notification_channel NOT NULL,
    channel_contact VARCHAR(255),
    messages        JSONB   NOT NULL DEFAULT '[]',  -- array de {role, content, ts}
    context         JSONB   NOT NULL DEFAULT '{}',
    intent          VARCHAR(100),
    outcome         VARCHAR(100),    -- 'APPOINTMENT_BOOKED','PAYMENT_ARRANGED',etc.
    outcome_reference_id UUID,
    human_takeover  BOOLEAN NOT NULL DEFAULT FALSE,
    assigned_to     UUID    REFERENCES users(id),
    started_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_message_at TIMESTAMPTZ,
    ended_at        TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_ai_conversations_clinic   ON ai_conversations(clinic_id);
CREATE INDEX idx_ai_conversations_patient  ON ai_conversations(patient_id);
CREATE INDEX idx_ai_conversations_active   ON ai_conversations(clinic_id, agent_type)
    WHERE ended_at IS NULL;

-- ============================================================
-- 12. INFRAESTRUCTURA: AUDIT LOG & OUTBOX
-- ============================================================

-- Audit log (HIPAA-like)
CREATE TABLE audit_logs (
    id              UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID    REFERENCES clinics(id),
    user_id         UUID    REFERENCES users(id),
    patient_id      UUID    REFERENCES patients(id),
    action          VARCHAR(100) NOT NULL,   -- 'clinical_record.view','invoice.create'
    resource_type   VARCHAR(100) NOT NULL,
    resource_id     UUID,
    old_values      JSONB,
    new_values      JSONB,
    ip_address      INET,
    user_agent      TEXT,
    request_id      VARCHAR(100),
    correlation_id  VARCHAR(100),
    result          VARCHAR(10) NOT NULL DEFAULT 'SUCCESS',  -- SUCCESS|FAILURE
    error_message   TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
) PARTITION BY RANGE (created_at);

-- Particiones mensuales (primeros 3 meses, el resto se crea via pg_cron)
CREATE TABLE audit_logs_2025_01 PARTITION OF audit_logs
    FOR VALUES FROM ('2025-01-01') TO ('2025-02-01');
CREATE TABLE audit_logs_2025_02 PARTITION OF audit_logs
    FOR VALUES FROM ('2025-02-01') TO ('2025-03-01');
CREATE TABLE audit_logs_2025_03 PARTITION OF audit_logs
    FOR VALUES FROM ('2025-03-01') TO ('2025-04-01');
-- ► Las particiones futuras se generan automáticamente con pg_cron

CREATE INDEX idx_audit_clinic    ON audit_logs(clinic_id, created_at);
CREATE INDEX idx_audit_user      ON audit_logs(user_id, created_at);
CREATE INDEX idx_audit_patient   ON audit_logs(patient_id, created_at) WHERE patient_id IS NOT NULL;
CREATE INDEX idx_audit_resource  ON audit_logs(resource_type, resource_id);

-- Transactional Outbox (patrón para publicación fiable de eventos)
CREATE TABLE outbox_events (
    id              UUID            PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID            REFERENCES clinics(id),
    aggregate_type  VARCHAR(100)    NOT NULL,
    aggregate_id    UUID            NOT NULL,
    event_type      VARCHAR(200)    NOT NULL,  -- dental.appointment.appointment.scheduled
    payload         JSONB           NOT NULL,
    headers         JSONB           NOT NULL DEFAULT '{}',
    status          outbox_status   NOT NULL DEFAULT 'PENDING',
    attempts        SMALLINT        NOT NULL DEFAULT 0,
    max_attempts    SMALLINT        NOT NULL DEFAULT 5,
    next_retry_at   TIMESTAMPTZ     NOT NULL DEFAULT NOW(),
    processed_at    TIMESTAMPTZ,
    error_message   TEXT,
    created_at      TIMESTAMPTZ     NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_outbox_pending ON outbox_events(status, next_retry_at)
    WHERE status IN ('PENDING','FAILED');
CREATE INDEX idx_outbox_type    ON outbox_events(event_type);

-- Dead Letter Queue
CREATE TABLE dead_letter_events (
    id              UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    outbox_event_id UUID    NOT NULL REFERENCES outbox_events(id),
    reason          TEXT    NOT NULL,
    moved_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- ============================================================
-- 13. MÓDULO: SAAS ADMIN (Superadmin + Suscripciones)
-- ============================================================

CREATE TABLE subscription_plans (
    id              UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    code            clinic_plan UNIQUE NOT NULL,
    name            VARCHAR(100) NOT NULL,
    description     TEXT,
    price_monthly   DECIMAL(10,2) NOT NULL DEFAULT 0,
    price_annually  DECIMAL(10,2) NOT NULL DEFAULT 0,
    currency        CHAR(3) NOT NULL DEFAULT 'USD',
    max_dentists    SMALLINT,
    max_patients_month INT,
    max_branches    SMALLINT,
    features        JSONB   NOT NULL DEFAULT '{}',   -- {ai_agents: true, white_label: false, ...}
    stripe_price_monthly_id VARCHAR(100),
    stripe_price_annual_id  VARCHAR(100),
    is_active       BOOLEAN NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
SELECT fn_create_updated_at_trigger('subscription_plans');

-- Feature flags por tenant y por plan
CREATE TABLE feature_flags (
    id          UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id   UUID    REFERENCES clinics(id) ON DELETE CASCADE, -- NULL = global
    flag_key    VARCHAR(100) NOT NULL,
    is_enabled  BOOLEAN NOT NULL DEFAULT FALSE,
    config      JSONB   NOT NULL DEFAULT '{}',
    expires_at  TIMESTAMPTZ,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(COALESCE(clinic_id, '00000000-0000-0000-0000-000000000000'::UUID), flag_key)
);
CREATE INDEX idx_feature_flags_clinic ON feature_flags(clinic_id) WHERE clinic_id IS NOT NULL;
SELECT fn_create_updated_at_trigger('feature_flags');

-- Historial de uso por tenant
CREATE TABLE usage_records (
    id              UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID    NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    period_month    DATE    NOT NULL,   -- primer día del mes
    patients_created INT    NOT NULL DEFAULT 0,
    appointments_completed INT NOT NULL DEFAULT 0,
    ai_tasks_executed INT   NOT NULL DEFAULT 0,
    ai_tokens_used  BIGINT  NOT NULL DEFAULT 0,
    storage_bytes   BIGINT  NOT NULL DEFAULT 0,
    sms_sent        INT     NOT NULL DEFAULT 0,
    whatsapp_sent   INT     NOT NULL DEFAULT 0,
    emails_sent     INT     NOT NULL DEFAULT 0,
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(clinic_id, period_month)
);
CREATE INDEX idx_usage_records_clinic ON usage_records(clinic_id, period_month);

-- Tickets de soporte
CREATE TABLE support_tickets (
    id              UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID    REFERENCES clinics(id),
    created_by_user UUID    REFERENCES users(id),
    subject         VARCHAR(255) NOT NULL,
    description     TEXT    NOT NULL,
    category        VARCHAR(50), -- 'BUG','FEATURE','BILLING','GENERAL'
    priority        VARCHAR(20) NOT NULL DEFAULT 'MEDIUM',
    status          VARCHAR(20) NOT NULL DEFAULT 'OPEN',
    assigned_to     UUID    REFERENCES users(id),
    resolved_at     TIMESTAMPTZ,
    closed_at       TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_support_tickets_clinic ON support_tickets(clinic_id, status);
SELECT fn_create_updated_at_trigger('support_tickets');

-- ============================================================
-- 14. ROW-LEVEL SECURITY (RLS)
-- ============================================================

-- Habilitar RLS en todas las tablas de datos clínicos / operativos
ALTER TABLE branches            ENABLE ROW LEVEL SECURITY;
ALTER TABLE chairs              ENABLE ROW LEVEL SECURITY;
ALTER TABLE users               ENABLE ROW LEVEL SECURITY;
ALTER TABLE user_permissions    ENABLE ROW LEVEL SECURITY;
ALTER TABLE work_schedules      ENABLE ROW LEVEL SECURITY;
ALTER TABLE schedule_exceptions ENABLE ROW LEVEL SECURITY;
ALTER TABLE treatment_catalog   ENABLE ROW LEVEL SECURITY;
ALTER TABLE communication_templates ENABLE ROW LEVEL SECURITY;
ALTER TABLE patients            ENABLE ROW LEVEL SECURITY;
ALTER TABLE patient_contacts    ENABLE ROW LEVEL SECURITY;
ALTER TABLE patient_consents    ENABLE ROW LEVEL SECURITY;
ALTER TABLE appointments        ENABLE ROW LEVEL SECURITY;
ALTER TABLE appointment_reminders ENABLE ROW LEVEL SECURITY;
ALTER TABLE waitlist_entries    ENABLE ROW LEVEL SECURITY;
ALTER TABLE clinical_records    ENABLE ROW LEVEL SECURITY;
ALTER TABLE clinical_record_evolutions ENABLE ROW LEVEL SECURITY;
ALTER TABLE odontogram_teeth    ENABLE ROW LEVEL SECURITY;
ALTER TABLE diagnoses           ENABLE ROW LEVEL SECURITY;
ALTER TABLE treatment_plans     ENABLE ROW LEVEL SECURITY;
ALTER TABLE treatment_plan_phases ENABLE ROW LEVEL SECURITY;
ALTER TABLE prescriptions       ENABLE ROW LEVEL SECURITY;
ALTER TABLE clinical_attachments ENABLE ROW LEVEL SECURITY;
ALTER TABLE clinical_embeddings ENABLE ROW LEVEL SECURITY;
ALTER TABLE invoices            ENABLE ROW LEVEL SECURITY;
ALTER TABLE invoice_items       ENABLE ROW LEVEL SECURITY;
ALTER TABLE payments            ENABLE ROW LEVEL SECURITY;
ALTER TABLE payment_plans       ENABLE ROW LEVEL SECURITY;
ALTER TABLE payment_plan_installments ENABLE ROW LEVEL SECURITY;
ALTER TABLE insurance_claims    ENABLE ROW LEVEL SECURITY;
ALTER TABLE collection_activities ENABLE ROW LEVEL SECURITY;
ALTER TABLE suppliers           ENABLE ROW LEVEL SECURITY;
ALTER TABLE products            ENABLE ROW LEVEL SECURITY;
ALTER TABLE stock_locations     ENABLE ROW LEVEL SECURITY;
ALTER TABLE stock_levels        ENABLE ROW LEVEL SECURITY;
ALTER TABLE stock_movements     ENABLE ROW LEVEL SECURITY;
ALTER TABLE purchase_orders     ENABLE ROW LEVEL SECURITY;
ALTER TABLE purchase_order_items ENABLE ROW LEVEL SECURITY;
ALTER TABLE patient_segments    ENABLE ROW LEVEL SECURITY;
ALTER TABLE patient_segment_members ENABLE ROW LEVEL SECURITY;
ALTER TABLE campaigns           ENABLE ROW LEVEL SECURITY;
ALTER TABLE campaign_sends      ENABLE ROW LEVEL SECURITY;
ALTER TABLE referral_codes      ENABLE ROW LEVEL SECURITY;
ALTER TABLE referral_conversions ENABLE ROW LEVEL SECURITY;
ALTER TABLE message_threads     ENABLE ROW LEVEL SECURITY;
ALTER TABLE messages            ENABLE ROW LEVEL SECURITY;
ALTER TABLE nps_surveys         ENABLE ROW LEVEL SECURITY;
ALTER TABLE metric_snapshots    ENABLE ROW LEVEL SECURITY;
ALTER TABLE kpi_targets         ENABLE ROW LEVEL SECURITY;
ALTER TABLE daily_summaries     ENABLE ROW LEVEL SECURITY;
ALTER TABLE ai_agent_tasks      ENABLE ROW LEVEL SECURITY;
ALTER TABLE ai_conversations    ENABLE ROW LEVEL SECURITY;
ALTER TABLE outbox_events       ENABLE ROW LEVEL SECURITY;
ALTER TABLE feature_flags       ENABLE ROW LEVEL SECURITY;
ALTER TABLE usage_records       ENABLE ROW LEVEL SECURITY;
ALTER TABLE support_tickets     ENABLE ROW LEVEL SECURITY;

-- ----------------------------------------------------------------
-- Roles de base de datos
-- ----------------------------------------------------------------
-- dentalos_app: rol de la aplicación, usa SET LOCAL para RLS
DO $$ BEGIN
    IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'dentalos_app') THEN
        CREATE ROLE dentalos_app LOGIN PASSWORD 'CHANGE_IN_VAULT';
    END IF;
    IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'dentalos_readonly') THEN
        CREATE ROLE dentalos_readonly LOGIN PASSWORD 'CHANGE_IN_VAULT';
    END IF;
END $$;

GRANT USAGE ON SCHEMA public TO dentalos_app, dentalos_readonly;
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO dentalos_app;
GRANT SELECT ON ALL TABLES IN SCHEMA public TO dentalos_readonly;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO dentalos_app;

-- ----------------------------------------------------------------
-- Función helper: obtiene el clinic_id del contexto de sesión
-- La app ejecuta: SET LOCAL app.current_clinic_id = '<uuid>';
-- ----------------------------------------------------------------
CREATE OR REPLACE FUNCTION fn_current_clinic_id() RETURNS UUID
LANGUAGE sql STABLE AS $$
    SELECT NULLIF(current_setting('app.current_clinic_id', TRUE), '')::UUID;
$$;

-- ----------------------------------------------------------------
-- Macro para crear política RLS estándar por clinic_id
-- ----------------------------------------------------------------
CREATE OR REPLACE FUNCTION fn_create_rls_policy(p_table TEXT)
RETURNS VOID LANGUAGE plpgsql AS $$
BEGIN
    EXECUTE format(
        'CREATE POLICY pol_%s_clinic_isolation ON %I
         USING (clinic_id = fn_current_clinic_id())',
        p_table, p_table
    );
END;
$$;

-- Aplicar política estándar a todas las tablas con clinic_id
DO $$
DECLARE
    tbl TEXT;
    tables TEXT[] := ARRAY[
        'branches','chairs','users','work_schedules','schedule_exceptions',
        'treatment_catalog','communication_templates','patients','patient_contacts',
        'patient_consents','appointments','appointment_reminders','waitlist_entries',
        'clinical_records','clinical_record_evolutions','odontogram_teeth','diagnoses',
        'treatment_plans','treatment_plan_phases','prescriptions','clinical_attachments',
        'clinical_embeddings','invoices','invoice_items','payments','payment_plans',
        'payment_plan_installments','insurance_claims','collection_activities',
        'suppliers','products','stock_locations','stock_levels','stock_movements',
        'purchase_orders','purchase_order_items','patient_segments',
        'patient_segment_members','campaigns','campaign_sends','referral_codes',
        'referral_conversions','message_threads','messages','nps_surveys',
        'metric_snapshots','kpi_targets','daily_summaries','ai_agent_tasks',
        'ai_conversations','outbox_events','usage_records','support_tickets'
    ];
BEGIN
    FOREACH tbl IN ARRAY tables LOOP
        PERFORM fn_create_rls_policy(tbl);
    END LOOP;
END;
$$;

-- Política especial para feature_flags (globales + por tenant)
CREATE POLICY pol_feature_flags_clinic ON feature_flags
    USING (clinic_id IS NULL OR clinic_id = fn_current_clinic_id());

-- Política especial para user_permissions (basada en user)
CREATE POLICY pol_user_permissions_clinic ON user_permissions
    USING (
        user_id IN (
            SELECT id FROM users WHERE clinic_id = fn_current_clinic_id()
        )
    );

-- El rol superadmin bypasea RLS
CREATE ROLE dentalos_superadmin LOGIN PASSWORD 'CHANGE_IN_VAULT';
GRANT ALL ON ALL TABLES IN SCHEMA public TO dentalos_superadmin;
ALTER ROLE dentalos_superadmin BYPASSRLS;

-- ============================================================
-- 15. TRIGGERS DE NEGOCIO
-- ============================================================

-- Trigger: Mantener ends_at sincronizado con scheduled_at + duration_minutes
CREATE OR REPLACE FUNCTION fn_appointment_set_ends_at()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    NEW.ends_at := NEW.scheduled_at + (NEW.duration_minutes || ' minutes')::INTERVAL;
    RETURN NEW;
END;
$$;
CREATE TRIGGER trg_appointment_ends_at
    BEFORE INSERT OR UPDATE OF scheduled_at, duration_minutes ON appointments
    FOR EACH ROW EXECUTE FUNCTION fn_appointment_set_ends_at();

-- Trigger: balance_due en invoices (columna generada ya hace esto, trigger para recalc paid_amount)
CREATE OR REPLACE FUNCTION fn_invoice_update_status()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.paid_amount >= NEW.total AND NEW.status NOT IN ('CANCELLED','VOID') THEN
        NEW.status := 'PAID';
    ELSIF NEW.paid_amount > 0 AND NEW.paid_amount < NEW.total AND NEW.status NOT IN ('CANCELLED','VOID') THEN
        NEW.status := 'PARTIAL';
    END IF;
    RETURN NEW;
END;
$$;
CREATE TRIGGER trg_invoice_status
    BEFORE UPDATE OF paid_amount ON invoices
    FOR EACH ROW EXECUTE FUNCTION fn_invoice_update_status();

-- Trigger: actualizar paid_amount en invoice al insertar un pago completado
CREATE OR REPLACE FUNCTION fn_payment_update_invoice()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.status = 'COMPLETED' THEN
        UPDATE invoices
        SET paid_amount = paid_amount + NEW.amount,
            updated_at  = NOW()
        WHERE id = NEW.invoice_id;

        UPDATE patients
        SET lifetime_value = lifetime_value + NEW.amount,
            updated_at     = NOW()
        WHERE id = NEW.patient_id;
    END IF;
    RETURN NEW;
END;
$$;
CREATE TRIGGER trg_payment_completed
    AFTER INSERT OR UPDATE OF status ON payments
    FOR EACH ROW
    WHEN (NEW.status = 'COMPLETED')
    EXECUTE FUNCTION fn_payment_update_invoice();

-- Trigger: generar referral_code al crear paciente
CREATE OR REPLACE FUNCTION fn_patient_generate_referral_code()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
DECLARE
    v_code VARCHAR(20);
BEGIN
    -- Código: 3 letras apellido + 5 dígitos aleatorios
    v_code := UPPER(LEFT(NEW.last_name, 3)) || LPAD(FLOOR(RANDOM()*99999)::TEXT, 5, '0');
    NEW.referral_code := v_code;
    RETURN NEW;
END;
$$;
CREATE TRIGGER trg_patient_referral_code
    BEFORE INSERT ON patients
    FOR EACH ROW
    WHEN (NEW.referral_code IS NULL)
    EXECUTE FUNCTION fn_patient_generate_referral_code();

-- Trigger: actualizar last_visit_at del paciente al completar cita
CREATE OR REPLACE FUNCTION fn_appointment_update_patient()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.status = 'COMPLETED' AND OLD.status != 'COMPLETED' THEN
        UPDATE patients
        SET last_visit_at = NEW.completed_at,
            updated_at    = NOW()
        WHERE id = NEW.patient_id;
    ELSIF NEW.status = 'NO_SHOW' AND OLD.status != 'NO_SHOW' THEN
        UPDATE patients
        SET no_show_count = no_show_count + 1,
            updated_at    = NOW()
        WHERE id = NEW.patient_id;
    ELSIF NEW.status = 'CANCELLED' AND OLD.status != 'CANCELLED' THEN
        UPDATE patients
        SET cancellation_count = cancellation_count + 1,
            updated_at         = NOW()
        WHERE id = NEW.patient_id;
    END IF;
    RETURN NEW;
END;
$$;
CREATE TRIGGER trg_appointment_patient_stats
    AFTER UPDATE OF status ON appointments
    FOR EACH ROW EXECUTE FUNCTION fn_appointment_update_patient();

-- Trigger: publicar evento en outbox al cambiar estado de cita
CREATE OR REPLACE FUNCTION fn_appointment_outbox()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
DECLARE
    v_event_type TEXT;
BEGIN
    IF OLD.status = NEW.status THEN RETURN NEW; END IF;

    v_event_type := CASE NEW.status
        WHEN 'CONFIRMED'    THEN 'dental.appointment.appointment.confirmed'
        WHEN 'CHECKED_IN'   THEN 'dental.appointment.appointment.checked_in'
        WHEN 'IN_PROGRESS'  THEN 'dental.appointment.appointment.started'
        WHEN 'COMPLETED'    THEN 'dental.appointment.appointment.completed'
        WHEN 'CANCELLED'    THEN 'dental.appointment.appointment.cancelled'
        WHEN 'NO_SHOW'      THEN 'dental.appointment.appointment.no_show'
        ELSE NULL
    END;

    IF v_event_type IS NOT NULL THEN
        INSERT INTO outbox_events (
            clinic_id, aggregate_type, aggregate_id, event_type, payload
        ) VALUES (
            NEW.clinic_id, 'appointment', NEW.id, v_event_type,
            jsonb_build_object(
                'appointment_id', NEW.id,
                'patient_id',     NEW.patient_id,
                'dentist_id',     NEW.dentist_id,
                'clinic_id',      NEW.clinic_id,
                'branch_id',      NEW.branch_id,
                'status',         NEW.status,
                'scheduled_at',   NEW.scheduled_at,
                'occurred_at',    NOW()
            )
        );
    END IF;
    RETURN NEW;
END;
$$;
CREATE TRIGGER trg_appointment_outbox
    AFTER UPDATE OF status ON appointments
    FOR EACH ROW EXECUTE FUNCTION fn_appointment_outbox();

-- Trigger: publicar evento en outbox al crear/pagar factura
CREATE OR REPLACE FUNCTION fn_invoice_outbox()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
DECLARE
    v_event_type TEXT;
BEGIN
    IF TG_OP = 'INSERT' THEN
        v_event_type := 'dental.billing.invoice.created';
    ELSIF OLD.status != NEW.status THEN
        v_event_type := CASE NEW.status
            WHEN 'PAID'    THEN 'dental.billing.invoice.paid'
            WHEN 'OVERDUE' THEN 'dental.billing.invoice.overdue'
            ELSE NULL
        END;
    END IF;

    IF v_event_type IS NOT NULL THEN
        INSERT INTO outbox_events (
            clinic_id, aggregate_type, aggregate_id, event_type, payload
        ) VALUES (
            NEW.clinic_id, 'invoice', NEW.id, v_event_type,
            jsonb_build_object(
                'invoice_id',  NEW.id,
                'patient_id',  NEW.patient_id,
                'clinic_id',   NEW.clinic_id,
                'status',      NEW.status,
                'total',       NEW.total,
                'balance_due', NEW.balance_due,
                'occurred_at', NOW()
            )
        );
    END IF;
    RETURN NEW;
END;
$$;
CREATE TRIGGER trg_invoice_outbox
    AFTER INSERT OR UPDATE OF status ON invoices
    FOR EACH ROW EXECUTE FUNCTION fn_invoice_outbox();

-- Trigger: actualizar stock_levels al insertar stock_movement
CREATE OR REPLACE FUNCTION fn_stock_movement_update_levels()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    INSERT INTO stock_levels (clinic_id, product_id, location_id, quantity)
    VALUES (NEW.clinic_id, NEW.product_id, NEW.location_id, NEW.quantity)
    ON CONFLICT (product_id, location_id)
    DO UPDATE SET
        quantity   = stock_levels.quantity + EXCLUDED.quantity,
        updated_at = NOW();
    RETURN NEW;
END;
$$;
CREATE TRIGGER trg_stock_movement_levels
    AFTER INSERT ON stock_movements
    FOR EACH ROW EXECUTE FUNCTION fn_stock_movement_update_levels();

-- Trigger: publicar evento si stock queda bajo
CREATE OR REPLACE FUNCTION fn_stock_level_alert()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
DECLARE
    v_product products%ROWTYPE;
    v_event_type TEXT;
BEGIN
    SELECT * INTO v_product FROM products WHERE id = NEW.product_id;

    IF NEW.available_qty <= 0 THEN
        v_event_type := 'dental.inventory.stock.critical';
    ELSIF NEW.available_qty <= v_product.reorder_point THEN
        v_event_type := 'dental.inventory.stock.low_threshold';
    END IF;

    IF v_event_type IS NOT NULL THEN
        INSERT INTO outbox_events (
            clinic_id, aggregate_type, aggregate_id, event_type, payload
        ) VALUES (
            NEW.clinic_id, 'stock_level', NEW.id, v_event_type,
            jsonb_build_object(
                'product_id',     NEW.product_id,
                'product_name',   v_product.name,
                'available_qty',  NEW.available_qty,
                'reorder_point',  v_product.reorder_point,
                'is_critical',    v_product.is_critical,
                'clinic_id',      NEW.clinic_id,
                'occurred_at',    NOW()
            )
        );
    END IF;
    RETURN NEW;
END;
$$;
CREATE TRIGGER trg_stock_level_alert
    AFTER UPDATE OF available_qty ON stock_levels
    FOR EACH ROW EXECUTE FUNCTION fn_stock_level_alert();

-- Trigger: publicar evento al crear paciente
CREATE OR REPLACE FUNCTION fn_patient_created_outbox()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    INSERT INTO outbox_events (
        clinic_id, aggregate_type, aggregate_id, event_type, payload
    ) VALUES (
        NEW.clinic_id, 'patient', NEW.id, 'dental.patient.patient.created',
        jsonb_build_object(
            'patient_id',  NEW.id,
            'clinic_id',   NEW.clinic_id,
            'source',      NEW.acquisition_source,
            'occurred_at', NOW()
        )
    );
    RETURN NEW;
END;
$$;
CREATE TRIGGER trg_patient_created_outbox
    AFTER INSERT ON patients
    FOR EACH ROW EXECUTE FUNCTION fn_patient_created_outbox();

-- Trigger: slugify en clinics
CREATE OR REPLACE FUNCTION fn_clinics_slug()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.slug IS NULL OR NEW.slug = '' THEN
        NEW.slug := fn_slugify(NEW.name) || '-' || LEFT(gen_random_uuid()::TEXT, 8);
    END IF;
    RETURN NEW;
END;
$$;
CREATE TRIGGER trg_clinics_slug
    BEFORE INSERT ON clinics
    FOR EACH ROW
    WHEN (NEW.slug IS NULL OR NEW.slug = '')
    EXECUTE FUNCTION fn_clinics_slug();

-- ============================================================
-- 16. VISTAS MATERIALIZADAS (Dashboards)
-- ============================================================

-- Vista: productividad del odontólogo en el último mes
CREATE MATERIALIZED VIEW mv_dentist_productivity AS
SELECT
    u.clinic_id,
    u.id                                AS dentist_id,
    u.first_name || ' ' || u.last_name  AS dentist_name,
    DATE_TRUNC('month', a.scheduled_at) AS month,
    COUNT(*)                            AS total_appointments,
    COUNT(*) FILTER (WHERE a.status = 'COMPLETED')  AS completed,
    COUNT(*) FILTER (WHERE a.status = 'NO_SHOW')    AS no_shows,
    COUNT(*) FILTER (WHERE a.status = 'CANCELLED')  AS cancelled,
    ROUND(
        COUNT(*) FILTER (WHERE a.status = 'NO_SHOW')::DECIMAL /
        NULLIF(COUNT(*),0) * 100, 2
    )                                               AS no_show_rate_pct,
    COALESCE(SUM(ii.total) FILTER (WHERE a.status = 'COMPLETED'), 0) AS revenue_generated,
    COALESCE(SUM(ii.commission_amount) FILTER (WHERE a.status = 'COMPLETED'), 0) AS commissions
FROM users u
JOIN appointments a ON a.dentist_id = u.id
LEFT JOIN invoice_items ii ON ii.dentist_id = u.id
    AND ii.invoice_id IN (SELECT id FROM invoices WHERE appointment_id = a.id)
WHERE u.role = 'DENTIST'
  AND a.scheduled_at >= NOW() - INTERVAL '13 months'
GROUP BY u.clinic_id, u.id, u.first_name, u.last_name,
         DATE_TRUNC('month', a.scheduled_at);

CREATE UNIQUE INDEX ON mv_dentist_productivity (clinic_id, dentist_id, month);

-- Vista: ocupación de sillas por semana
CREATE MATERIALIZED VIEW mv_chair_occupancy AS
SELECT
    c.clinic_id,
    c.branch_id,
    c.id                            AS chair_id,
    c.name                          AS chair_name,
    DATE_TRUNC('week', a.scheduled_at) AS week,
    COUNT(*)                        AS total_slots_used,
    SUM(a.duration_minutes)         AS total_minutes_used,
    -- Suponemos 8h/día × 5 días = 2400 min/semana por silla
    ROUND(SUM(a.duration_minutes)::DECIMAL / 2400 * 100, 2) AS occupancy_pct
FROM chairs c
LEFT JOIN appointments a ON a.chair_id = c.id
    AND a.status IN ('COMPLETED','IN_PROGRESS')
    AND a.scheduled_at >= NOW() - INTERVAL '13 weeks'
GROUP BY c.clinic_id, c.branch_id, c.id, c.name,
         DATE_TRUNC('week', a.scheduled_at);

CREATE UNIQUE INDEX ON mv_chair_occupancy (clinic_id, chair_id, week);

-- Vista: resumen financiero mensual
CREATE MATERIALIZED VIEW mv_financial_summary AS
SELECT
    i.clinic_id,
    DATE_TRUNC('month', i.issued_at) AS month,
    COUNT(*)                          AS invoices_total,
    COUNT(*) FILTER (WHERE i.status = 'PAID')    AS invoices_paid,
    COUNT(*) FILTER (WHERE i.status = 'OVERDUE') AS invoices_overdue,
    SUM(i.total)                      AS total_billed,
    SUM(i.paid_amount)                AS total_collected,
    SUM(i.balance_due) FILTER (WHERE i.status = 'OVERDUE') AS overdue_amount,
    ROUND(SUM(i.paid_amount)::DECIMAL / NULLIF(SUM(i.total), 0) * 100, 2) AS collection_rate_pct,
    -- DSO aproximado
    ROUND(
        AVG(
            EXTRACT(EPOCH FROM (p.processed_at - i.issued_at)) / 86400.0
        ) FILTER (WHERE i.status = 'PAID'), 1
    ) AS avg_dso_days
FROM invoices i
LEFT JOIN payments p ON p.invoice_id = i.id AND p.status = 'COMPLETED'
WHERE i.issued_at >= NOW() - INTERVAL '13 months'
GROUP BY i.clinic_id, DATE_TRUNC('month', i.issued_at);

CREATE UNIQUE INDEX ON mv_financial_summary (clinic_id, month);

-- Vista: top tratamientos por ingreso
CREATE MATERIALIZED VIEW mv_top_treatments AS
SELECT
    ii.clinic_id,
    tc.id           AS treatment_id,
    tc.name         AS treatment_name,
    tc.category,
    DATE_TRUNC('month', i.issued_at) AS month,
    COUNT(*)        AS times_performed,
    SUM(ii.total)   AS total_revenue,
    AVG(ii.unit_price) AS avg_price
FROM invoice_items ii
JOIN treatment_catalog tc ON tc.id = ii.treatment_id
JOIN invoices i ON i.id = ii.invoice_id
WHERE i.status NOT IN ('CANCELLED','VOID')
  AND i.issued_at >= NOW() - INTERVAL '13 months'
GROUP BY ii.clinic_id, tc.id, tc.name, tc.category,
         DATE_TRUNC('month', i.issued_at);

CREATE INDEX ON mv_top_treatments (clinic_id, month, total_revenue DESC);

-- ============================================================
-- 17. FUNCIONES DE REFRESCO DE VISTAS
-- ============================================================

CREATE OR REPLACE FUNCTION fn_refresh_materialized_views()
RETURNS VOID LANGUAGE plpgsql AS $$
BEGIN
    REFRESH MATERIALIZED VIEW CONCURRENTLY mv_dentist_productivity;
    REFRESH MATERIALIZED VIEW CONCURRENTLY mv_chair_occupancy;
    REFRESH MATERIALIZED VIEW CONCURRENTLY mv_financial_summary;
    REFRESH MATERIALIZED VIEW CONCURRENTLY mv_top_treatments;
END;
$$;

-- ============================================================
-- 18. FUNCIONES DE NEGOCIO
-- ============================================================

-- Función: obtener slots disponibles para un odontólogo en un rango de fechas
CREATE OR REPLACE FUNCTION fn_get_available_slots(
    p_clinic_id     UUID,
    p_dentist_id    UUID,
    p_branch_id     UUID,
    p_date_from     DATE,
    p_date_to       DATE,
    p_duration_min  INT DEFAULT 30
)
RETURNS TABLE (
    slot_start  TIMESTAMPTZ,
    slot_end    TIMESTAMPTZ,
    chair_id    UUID
) LANGUAGE plpgsql STABLE AS $$
DECLARE
    v_tz TEXT;
BEGIN
    SELECT timezone INTO v_tz FROM clinics WHERE id = p_clinic_id;
    IF v_tz IS NULL THEN v_tz := 'America/Bogota'; END IF;

    RETURN QUERY
    WITH
    -- Horarios de trabajo del odontólogo
    schedule_slots AS (
        SELECT
            (p_date_from + s.offset_days + (ws.start_time AT TIME ZONE v_tz - '00:00'::INTERVAL)) AT TIME ZONE v_tz AS day_start,
            (p_date_from + s.offset_days + (ws.end_time   AT TIME ZONE v_tz - '00:00'::INTERVAL)) AT TIME ZONE v_tz AS day_end,
            ws.slot_duration_minutes,
            ws.break_start,
            ws.break_end
        FROM work_schedules ws
        CROSS JOIN LATERAL (
            SELECT generate_series(0, p_date_to - p_date_from) AS offset_days
        ) s
        WHERE ws.user_id    = p_dentist_id
          AND ws.branch_id  = p_branch_id
          AND ws.is_active  = TRUE
          AND ws.day_of_week = EXTRACT(DOW FROM (p_date_from + s.offset_days))
          AND NOT EXISTS (
              SELECT 1 FROM schedule_exceptions se
              WHERE (se.user_id = p_dentist_id OR se.user_id IS NULL)
                AND se.exception_date = (p_date_from + s.offset_days)
                AND se.clinic_id = p_clinic_id
          )
    ),
    -- Generar todos los slots
    all_slots AS (
        SELECT
            gs.slot_start,
            gs.slot_start + (p_duration_min || ' minutes')::INTERVAL AS slot_end
        FROM schedule_slots ss
        CROSS JOIN LATERAL (
            SELECT generate_series(
                ss.day_start,
                ss.day_end - (p_duration_min || ' minutes')::INTERVAL,
                (ss.slot_duration_minutes || ' minutes')::INTERVAL
            ) AS slot_start
        ) gs
        WHERE -- excluir breaks
            NOT (
                ss.break_start IS NOT NULL AND ss.break_end IS NOT NULL
                AND gs.slot_start < (DATE(gs.slot_start) + ss.break_end)   AT TIME ZONE v_tz
                AND gs.slot_start + (p_duration_min || ' minutes')::INTERVAL
                    > (DATE(gs.slot_start) + ss.break_start) AT TIME ZONE v_tz
            )
    )
    -- Filtrar los que ya tienen cita
    SELECT
        sl.slot_start,
        sl.slot_end,
        ch.id AS chair_id
    FROM all_slots sl
    -- Buscar silla libre en ese slot
    JOIN chairs ch ON ch.branch_id = p_branch_id AND ch.is_active = TRUE
    WHERE NOT EXISTS (
        SELECT 1 FROM appointments a
        WHERE a.dentist_id  = p_dentist_id
          AND a.clinic_id   = p_clinic_id
          AND a.status NOT IN ('CANCELLED','NO_SHOW')
          AND a.scheduled_at < sl.slot_end
          AND a.ends_at     > sl.slot_start
    )
    AND NOT EXISTS (
        SELECT 1 FROM appointments a
        WHERE a.chair_id    = ch.id
          AND a.status NOT IN ('CANCELLED','NO_SHOW')
          AND a.scheduled_at < sl.slot_end
          AND a.ends_at     > sl.slot_start
    )
    ORDER BY sl.slot_start
    LIMIT 200;
END;
$$;

-- Función: calcular NPS de clínica en rango de fechas
CREATE OR REPLACE FUNCTION fn_calculate_nps(
    p_clinic_id UUID,
    p_from DATE,
    p_to DATE
)
RETURNS JSONB LANGUAGE plpgsql STABLE AS $$
DECLARE
    v_promoters  INT;
    v_passives   INT;
    v_detractors INT;
    v_total      INT;
    v_nps        DECIMAL(5,2);
BEGIN
    SELECT
        COUNT(*) FILTER (WHERE score >= 9)  INTO v_promoters
    FROM nps_surveys
    WHERE clinic_id     = p_clinic_id
      AND responded_at IS NOT NULL
      AND responded_at BETWEEN p_from AND p_to;

    SELECT
        COUNT(*) FILTER (WHERE score BETWEEN 7 AND 8),
        COUNT(*) FILTER (WHERE score <= 6),
        COUNT(*)
    INTO v_passives, v_detractors, v_total
    FROM nps_surveys
    WHERE clinic_id     = p_clinic_id
      AND responded_at IS NOT NULL
      AND responded_at BETWEEN p_from AND p_to;

    IF v_total = 0 THEN
        RETURN jsonb_build_object('nps', NULL, 'total', 0);
    END IF;

    v_nps := ROUND(((v_promoters - v_detractors)::DECIMAL / v_total) * 100, 2);

    RETURN jsonb_build_object(
        'nps',        v_nps,
        'promoters',  v_promoters,
        'passives',   v_passives,
        'detractors', v_detractors,
        'total',      v_total
    );
END;
$$;

-- Función: marcar facturas vencidas (llamada por cron)
CREATE OR REPLACE FUNCTION fn_mark_overdue_invoices()
RETURNS INT LANGUAGE plpgsql AS $$
DECLARE
    v_updated INT;
BEGIN
    WITH updated AS (
        UPDATE invoices
        SET status     = 'OVERDUE',
            updated_at = NOW()
        WHERE status   IN ('ISSUED','PARTIAL')
          AND due_date  < CURRENT_DATE
          AND balance_due > 0
        RETURNING id, clinic_id, patient_id, total, balance_due
    ),
    outbox AS (
        INSERT INTO outbox_events (
            clinic_id, aggregate_type, aggregate_id, event_type, payload
        )
        SELECT
            clinic_id,
            'invoice',
            id,
            'dental.billing.invoice.overdue',
            jsonb_build_object(
                'invoice_id',  id,
                'patient_id',  patient_id,
                'clinic_id',   clinic_id,
                'balance_due', balance_due,
                'occurred_at', NOW()
            )
        FROM updated
    )
    SELECT COUNT(*) INTO v_updated FROM updated;

    RETURN v_updated;
END;
$$;

-- Función: detectar y marcar no-shows (llamada por cron)
CREATE OR REPLACE FUNCTION fn_detect_no_shows(p_grace_minutes INT DEFAULT 15)
RETURNS INT LANGUAGE plpgsql AS $$
DECLARE
    v_updated INT;
BEGIN
    WITH updated AS (
        UPDATE appointments
        SET status     = 'NO_SHOW',
            updated_at = NOW()
        WHERE status   = 'CONFIRMED'
          AND ends_at  < NOW() - (p_grace_minutes || ' minutes')::INTERVAL
          AND check_in_at IS NULL
        RETURNING id, clinic_id, patient_id, dentist_id, no_show_penalty
    )
    SELECT COUNT(*) INTO v_updated FROM updated;

    RETURN v_updated;
END;
$$;

-- Función: obtener dashboard rápido de clínica
CREATE OR REPLACE FUNCTION fn_clinic_dashboard(p_clinic_id UUID)
RETURNS JSONB LANGUAGE plpgsql STABLE AS $$
DECLARE
    v_result JSONB;
BEGIN
    SELECT jsonb_build_object(
        'today', jsonb_build_object(
            'appointments_total',    COUNT(*) FILTER (WHERE a.scheduled_at::DATE = CURRENT_DATE),
            'appointments_completed',COUNT(*) FILTER (WHERE a.scheduled_at::DATE = CURRENT_DATE AND a.status = 'COMPLETED'),
            'appointments_pending',  COUNT(*) FILTER (WHERE a.scheduled_at::DATE = CURRENT_DATE AND a.status IN ('SCHEDULED','CONFIRMED')),
            'in_waiting_room',       COUNT(*) FILTER (WHERE a.scheduled_at::DATE = CURRENT_DATE AND a.status = 'CHECKED_IN')
        ),
        'month', jsonb_build_object(
            'revenue',    COALESCE(SUM(i.total) FILTER (WHERE i.issued_at >= DATE_TRUNC('month', NOW())), 0),
            'collected',  COALESCE(SUM(i.paid_amount) FILTER (WHERE i.issued_at >= DATE_TRUNC('month', NOW())), 0),
            'new_patients', (
                SELECT COUNT(*) FROM patients p
                WHERE p.clinic_id = p_clinic_id
                  AND p.created_at >= DATE_TRUNC('month', NOW())
                  AND p.deleted_at IS NULL
            )
        )
    ) INTO v_result
    FROM appointments a
    LEFT JOIN invoices i ON i.appointment_id = a.id
    WHERE a.clinic_id = p_clinic_id;

    RETURN v_result;
END;
$$;

-- ============================================================
-- 19. DATOS DE SISTEMA (Permisos base y planes)
-- ============================================================

INSERT INTO permissions (id, code, description) VALUES
    (gen_random_uuid(), 'appointment:read',          'Ver citas'),
    (gen_random_uuid(), 'appointment:create',        'Crear citas'),
    (gen_random_uuid(), 'appointment:update',        'Modificar citas'),
    (gen_random_uuid(), 'appointment:cancel',        'Cancelar citas'),
    (gen_random_uuid(), 'patient:read',              'Ver pacientes'),
    (gen_random_uuid(), 'patient:create',            'Crear pacientes'),
    (gen_random_uuid(), 'patient:update',            'Modificar pacientes'),
    (gen_random_uuid(), 'patient:delete',            'Archivar pacientes'),
    (gen_random_uuid(), 'clinical:read',             'Ver historia clínica'),
    (gen_random_uuid(), 'clinical:write',            'Escribir historia clínica'),
    (gen_random_uuid(), 'clinical:sign',             'Firmar historia clínica'),
    (gen_random_uuid(), 'billing:read',              'Ver facturas'),
    (gen_random_uuid(), 'billing:create',            'Crear facturas'),
    (gen_random_uuid(), 'billing:apply_payment',     'Registrar pagos'),
    (gen_random_uuid(), 'billing:cancel_invoice',    'Anular facturas'),
    (gen_random_uuid(), 'inventory:read',            'Ver inventario'),
    (gen_random_uuid(), 'inventory:write',           'Modificar inventario'),
    (gen_random_uuid(), 'inventory:purchase_order',  'Gestionar órdenes de compra'),
    (gen_random_uuid(), 'reports:view',              'Ver reportes'),
    (gen_random_uuid(), 'reports:export',            'Exportar reportes'),
    (gen_random_uuid(), 'marketing:read',            'Ver campañas'),
    (gen_random_uuid(), 'marketing:write',           'Gestionar campañas'),
    (gen_random_uuid(), 'clinic:configure',          'Configurar clínica'),
    (gen_random_uuid(), 'users:manage',              'Gestionar usuarios'),
    (gen_random_uuid(), 'ai_agents:use',             'Usar AI Agents')
ON CONFLICT DO NOTHING;

INSERT INTO subscription_plans (id, code, name, description, price_monthly, price_annually, max_dentists, max_patients_month, max_branches, features)
VALUES
    (gen_random_uuid(), 'FREE',       'Free',       'Para clínicas pequeñas que están empezando',
     0,    0,    1, 100,  1,
     '{"ai_agents":false,"white_label":false,"api_access":false,"advanced_reports":false,"multi_branch":false}'::JSONB),
    (gen_random_uuid(), 'STARTER',    'Starter',    'Para clínicas en crecimiento',
     49,   490,  3, 500,  2,
     '{"ai_agents":false,"white_label":false,"api_access":false,"advanced_reports":true,"multi_branch":true}'::JSONB),
    (gen_random_uuid(), 'PRO',        'Pro',        'Para clínicas establecidas con múltiples odontólogos',
     149,  1490, 10, NULL, 5,
     '{"ai_agents":true,"white_label":false,"api_access":true,"advanced_reports":true,"multi_branch":true,"ai_scheduler":true,"ai_collector":true}'::JSONB),
    (gen_random_uuid(), 'ENTERPRISE', 'Enterprise', 'Para grupos de clínicas. White-label y SLA 99.9%',
     499,  4990, NULL, NULL, NULL,
     '{"ai_agents":true,"white_label":true,"api_access":true,"advanced_reports":true,"multi_branch":true,"ai_scheduler":true,"ai_collector":true,"ai_diagnostic":true,"ai_inventory":true,"ai_marketing":true,"sla_999":true,"ip_allowlist":true}'::JSONB)
ON CONFLICT (code) DO NOTHING;

-- ============================================================
-- 20. ÍNDICES ADICIONALES DE PERFORMANCE
-- ============================================================

-- Búsqueda fuzzy de pacientes por teléfono
CREATE INDEX idx_patients_phone_trgm ON patients USING GIN(phone gin_trgm_ops);

-- Facturas pendientes por vencer (aging report)
CREATE INDEX idx_invoices_aging ON invoices (clinic_id, due_date, balance_due)
    WHERE status IN ('ISSUED','PARTIAL','OVERDUE');

-- Citas próximas para recordatorios
CREATE INDEX idx_appt_upcoming_reminders ON appointments (scheduled_at, status, clinic_id)
    WHERE status IN ('SCHEDULED','CONFIRMED')
      AND reminder_24h_sent_at IS NULL;

-- Outbox: procesamiento eficiente
CREATE INDEX idx_outbox_process ON outbox_events (next_retry_at, status, attempts)
    WHERE status IN ('PENDING','FAILED') AND attempts < max_attempts;

-- AI tasks activas
CREATE INDEX idx_ai_tasks_active ON ai_agent_tasks (clinic_id, agent_type, created_at)
    WHERE status IN ('PENDING','RUNNING');

-- NPS no respondidos (seguimiento)
CREATE INDEX idx_nps_pending_response ON nps_surveys (clinic_id, sent_at)
    WHERE responded_at IS NULL;

-- Embeddings clínicos por paciente
CREATE INDEX idx_clinical_emb_patient ON clinical_embeddings (patient_id);

-- ============================================================
-- 21. COMENTARIOS DE DOCUMENTACIÓN
-- ============================================================

COMMENT ON TABLE clinics                    IS 'Tenant root — una clínica = un tenant aislado por RLS';
COMMENT ON TABLE branches                   IS 'Sedes físicas de una clínica';
COMMENT ON TABLE chairs                     IS 'Sillas/boxes dentales por sede';
COMMENT ON TABLE users                      IS 'Personal de la clínica: odontólogos, asistentes, recepcionistas, admins';
COMMENT ON TABLE patients                   IS 'Pacientes registrados en la clínica';
COMMENT ON TABLE appointments               IS 'Citas odontológicas (aggregate central del dominio)';
COMMENT ON TABLE clinical_records           IS 'Historia clínica electrónica — política append-only';
COMMENT ON TABLE clinical_record_evolutions IS 'Evoluciones de la historia clínica (append-only, sin UPDATE)';
COMMENT ON TABLE odontogram_teeth           IS 'Estado individual de cada diente para el odontograma interactivo';
COMMENT ON TABLE treatment_plans            IS 'Planes de tratamiento multi-fase';
COMMENT ON TABLE invoices                   IS 'Facturas — balance_due es columna generada (total - paid_amount)';
COMMENT ON TABLE payments                   IS 'Pagos individuales; trigger actualiza invoices.paid_amount';
COMMENT ON TABLE payment_plans              IS 'Planes de cuotas para invoices de alto valor';
COMMENT ON TABLE outbox_events              IS 'Transactional Outbox Pattern — garantiza exactly-once event delivery';
COMMENT ON TABLE audit_logs                 IS 'Log de auditoría particionado mensualmente (HIPAA-like)';
COMMENT ON TABLE ai_agent_tasks             IS 'Tareas asignadas a los AI Agents (SchedulerBot, CollectorBot, etc.)';
COMMENT ON TABLE clinical_embeddings        IS 'Embeddings pgvector de historias clínicas para búsqueda semántica';
COMMENT ON COLUMN invoices.balance_due      IS 'Columna generada: total - paid_amount. Se actualiza automáticamente.';
COMMENT ON COLUMN appointments.ends_at      IS 'Calculado automáticamente por trigger: scheduled_at + duration_minutes';
COMMENT ON COLUMN patients.referral_code    IS 'Código único generado por trigger al crear el paciente';

-- ============================================================
-- FIN DEL SCHEMA — DentalOS v1.0.0
-- ============================================================
