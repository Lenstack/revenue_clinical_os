-- =============================================================================
-- DentalOS v3.0.0 — Production-Ready PostgreSQL Schema
-- Stack: PostgreSQL 16+ · RLS multi-tenant · pgvector
-- Paradigm: Agent-as-a-Service (AaaS) · Multi-tenant SaaS
-- =============================================================================
-- ORDEN DE EJECUCIÓN:
--   0. Extensiones
--   1. Funciones de utilidad
--   2. ENUMs
--   3. Clinica (tenant root)
--   4. Pacientes
--   5. Agendamiento
--   6. Historia Clínica
--   7. Facturación
--   8. Inventario
--   9. Agentes (AaaS)
--  10. Comunicaciones y Marketing
--  11. Outbox (EDA)
--  12. RLS Policies
--  13. Roles de base de datos
--  14. Vistas operacionales
-- =============================================================================


-- ─────────────────────────────────────────────────────────────────────────────
-- 0. EXTENSIONES
-- ─────────────────────────────────────────────────────────────────────────────

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";    -- gen_random_uuid() (respaldo)
CREATE EXTENSION IF NOT EXISTS "pgcrypto";     -- gen_random_uuid(), crypt()
CREATE EXTENSION IF NOT EXISTS "pg_trgm";      -- búsqueda fuzzy GIN
CREATE EXTENSION IF NOT EXISTS "unaccent";     -- búsqueda sin tildes
CREATE EXTENSION IF NOT EXISTS "vector";       -- pgvector para embeddings AI


-- ─────────────────────────────────────────────────────────────────────────────
-- 1. FUNCIONES DE UTILIDAD
-- ─────────────────────────────────────────────────────────────────────────────

-- Trigger reutilizable para updated_at automático
CREATE OR REPLACE FUNCTION fn_set_updated_at()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$;

-- Helper para registrar el trigger en cualquier tabla
CREATE OR REPLACE FUNCTION fn_create_updated_at_trigger(p_table TEXT)
RETURNS VOID LANGUAGE plpgsql AS $$
BEGIN
    EXECUTE format(
        'CREATE OR REPLACE TRIGGER trg_%s_updated_at
         BEFORE UPDATE ON %I
         FOR EACH ROW EXECUTE FUNCTION fn_set_updated_at()',
        p_table, p_table
    );
END;
$$;

-- Helper para crear política RLS estándar por clinic_id
CREATE OR REPLACE FUNCTION fn_create_clinic_rls_policy(p_table TEXT)
RETURNS VOID LANGUAGE plpgsql AS $$
BEGIN
    EXECUTE format(
        'CREATE POLICY rls_%s_clinic ON %I
         USING (
             clinic_id = current_setting(''app.clinic_id'', TRUE)::UUID
             OR current_setting(''app.role'', TRUE) = ''SUPERADMIN''
         )',
        p_table, p_table
    );
END;
$$;


-- ─────────────────────────────────────────────────────────────────────────────
-- 2. ENUMs
-- ─────────────────────────────────────────────────────────────────────────────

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


-- ─────────────────────────────────────────────────────────────────────────────
-- 3. MÓDULO: CLÍNICA (TENANT ROOT)
-- ─────────────────────────────────────────────────────────────────────────────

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
    settings                JSONB        NOT NULL DEFAULT '{}',  -- política cancelación, comisiones, no-show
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
CREATE INDEX idx_clinics_status     ON clinics(status)       WHERE deleted_at IS NULL;
CREATE INDEX idx_clinics_stripe_cus ON clinics(stripe_customer_id) WHERE stripe_customer_id IS NOT NULL;
SELECT fn_create_updated_at_trigger('clinics');

-- ── Sedes ──────────────────────────────────────────────────────────────────
CREATE TABLE branches (
    id           UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id    UUID         NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    name         VARCHAR(255) NOT NULL,
    address      TEXT         NOT NULL,
    city         VARCHAR(100) NOT NULL,
    phone        VARCHAR(20),
    email        VARCHAR(255),
    is_main      BOOLEAN      NOT NULL DEFAULT FALSE,
    is_active    BOOLEAN      NOT NULL DEFAULT TRUE,
    settings     JSONB        NOT NULL DEFAULT '{}',
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    deleted_at   TIMESTAMPTZ
);
CREATE INDEX idx_branches_clinic ON branches(clinic_id) WHERE deleted_at IS NULL;
SELECT fn_create_updated_at_trigger('branches');

-- ── Sillas / Unidades dentales ─────────────────────────────────────────────
CREATE TABLE chairs (
    id          UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id   UUID         NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    branch_id   UUID         NOT NULL REFERENCES branches(id),
    name        VARCHAR(100) NOT NULL,
    specialties TEXT[],
    equipment   JSONB        NOT NULL DEFAULT '{}',
    is_active   BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_chairs_branch ON chairs(branch_id) WHERE is_active;
SELECT fn_create_updated_at_trigger('chairs');

-- ── Usuarios del sistema ───────────────────────────────────────────────────
CREATE TABLE users (
    id                     UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id              UUID         NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    branch_id              UUID         REFERENCES branches(id),
    email                  VARCHAR(255) NOT NULL,
    phone                  VARCHAR(20),
    password_hash          TEXT         NOT NULL,
    first_name             VARCHAR(100) NOT NULL,
    last_name              VARCHAR(100) NOT NULL,
    role                   user_role    NOT NULL DEFAULT 'RECEPTIONIST',
    license_number         VARCHAR(100),                         -- Registro Odontológico
    specialties            TEXT[],
    commission_rate        DECIMAL(5,2) DEFAULT 0,
    color_calendar         CHAR(7),
    totp_secret            TEXT,
    totp_enabled           BOOLEAN      NOT NULL DEFAULT FALSE,
    failed_login_attempts  SMALLINT     NOT NULL DEFAULT 0,
    locked_until           TIMESTAMPTZ,
    status                 VARCHAR(20)  NOT NULL DEFAULT 'PENDING_VERIFICATION',
    email_verified         BOOLEAN      NOT NULL DEFAULT FALSE,
    last_login_at          TIMESTAMPTZ,
    avatar_url             TEXT,
    preferences            JSONB        NOT NULL DEFAULT '{}',
    reset_token            TEXT,
    reset_token_expires_at TIMESTAMPTZ,
    created_at             TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at             TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    deleted_at             TIMESTAMPTZ,
    UNIQUE(email, clinic_id)
);
CREATE INDEX idx_users_clinic ON users(clinic_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_users_email  ON users(email)     WHERE deleted_at IS NULL;
SELECT fn_create_updated_at_trigger('users');

-- ── Tokens de refresco (Auth JWE) ─────────────────────────────────────────
CREATE TABLE refresh_tokens (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id  UUID        NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    user_id    UUID        NOT NULL REFERENCES users(id)   ON DELETE CASCADE,
    token_hash TEXT        NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,
    user_agent TEXT,
    ip_address INET,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_refresh_tokens_user    ON refresh_tokens(user_id)    WHERE revoked_at IS NULL;
CREATE INDEX idx_refresh_tokens_expires ON refresh_tokens(expires_at) WHERE revoked_at IS NULL;

-- ── Horarios de trabajo (disponibilidad) ──────────────────────────────────
CREATE TABLE work_schedules (
    id                    UUID      PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id             UUID      NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    user_id               UUID      NOT NULL REFERENCES users(id)   ON DELETE CASCADE,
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
CREATE INDEX idx_work_schedules_user   ON work_schedules(user_id,    day_of_week) WHERE is_active;
CREATE INDEX idx_work_schedules_branch ON work_schedules(branch_id,  day_of_week) WHERE is_active;
SELECT fn_create_updated_at_trigger('work_schedules');

-- ── Excepciones de horario (vacaciones, festivos) ────────────────────────
CREATE TABLE schedule_exceptions (
    id             UUID      PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id      UUID      NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    user_id        UUID      NOT NULL REFERENCES users(id)   ON DELETE CASCADE,
    branch_id      UUID      REFERENCES branches(id),
    exception_date DATE      NOT NULL,
    is_full_day    BOOLEAN   NOT NULL DEFAULT TRUE,
    start_time     TIME,
    end_time       TIME,
    reason         VARCHAR(100),
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_schedule_exceptions_user ON schedule_exceptions(user_id, exception_date);
SELECT fn_create_updated_at_trigger('schedule_exceptions');

-- ── Catálogo de tratamientos ───────────────────────────────────────────────
CREATE TABLE treatment_catalog (
    id               UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id        UUID          NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    code             VARCHAR(50),
    name             VARCHAR(255)  NOT NULL,
    description      TEXT,
    category         VARCHAR(100),
    default_price    DECIMAL(12,2) NOT NULL DEFAULT 0,
    duration_minutes SMALLINT      NOT NULL DEFAULT 30,
    requires_lab     BOOLEAN       NOT NULL DEFAULT FALSE,
    consumables      JSONB         NOT NULL DEFAULT '[]',        -- [{product_id, qty}]
    is_active        BOOLEAN       NOT NULL DEFAULT TRUE,
    created_at       TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_treatment_catalog_clinic ON treatment_catalog(clinic_id) WHERE is_active;
CREATE INDEX idx_treatment_catalog_code   ON treatment_catalog(clinic_id, code) WHERE code IS NOT NULL;
SELECT fn_create_updated_at_trigger('treatment_catalog');


-- ─────────────────────────────────────────────────────────────────────────────
-- 4. MÓDULO: PACIENTES
-- ─────────────────────────────────────────────────────────────────────────────

CREATE TABLE patients (
    id                   UUID           PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id            UUID           NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    external_id          VARCHAR(100),
    document_type        VARCHAR(20),
    document_number      VARCHAR(50),
    first_name           VARCHAR(100)   NOT NULL,
    last_name            VARCHAR(100)   NOT NULL,
    date_of_birth        DATE,
    gender               VARCHAR(20),
    email                VARCHAR(255),
    phone                VARCHAR(20)    NOT NULL,
    phone_secondary      VARCHAR(20),
    address              TEXT,
    city                 VARCHAR(100),
    country_code         CHAR(2)        NOT NULL DEFAULT 'CO',
    emergency_contact    JSONB,                                  -- {name, phone, relationship}
    allergies            TEXT[],
    current_medications  TEXT[],
    medical_conditions   TEXT[],
    blood_type           VARCHAR(5),
    medical_notes        TEXT,
    insurance_provider   VARCHAR(255),
    insurance_policy_no  VARCHAR(100),
    insurance_expires_at DATE,
    insurance_coverage   JSONB,                                  -- {procedures[], coverage_pct}
    acquisition_source   VARCHAR(100),
    referred_by          UUID           REFERENCES patients(id),
    -- ── AI Scoring ────────────────────────────────────────────────
    lifetime_value       DECIMAL(12,2)  NOT NULL DEFAULT 0,
    churn_risk_score     DECIMAL(5,4)   NOT NULL DEFAULT 0 CHECK (churn_risk_score BETWEEN 0 AND 1),
    pltv_score           DECIMAL(12,2)  NOT NULL DEFAULT 0,
    no_show_count        SMALLINT       NOT NULL DEFAULT 0,
    cancellation_count   SMALLINT       NOT NULL DEFAULT 0,
    last_visit_at        TIMESTAMPTZ,
    next_visit_at        TIMESTAMPTZ,
    status               patient_status NOT NULL DEFAULT 'ACTIVE',
    tags                 TEXT[],
    notes                TEXT,
    -- ── Consentimientos ────────────────────────────────────────────
    consent_data_at      TIMESTAMPTZ,
    consent_marketing    BOOLEAN        NOT NULL DEFAULT FALSE,
    consent_clinical     BOOLEAN        NOT NULL DEFAULT FALSE,
    -- ── Portal del paciente ────────────────────────────────────────
    portal_enabled       BOOLEAN        NOT NULL DEFAULT FALSE,
    portal_password_hash TEXT,
    portal_last_login_at TIMESTAMPTZ,
    -- ── Referidos ─────────────────────────────────────────────────
    referral_code        VARCHAR(20)    UNIQUE,
    created_by           UUID           REFERENCES users(id),
    created_at           TIMESTAMPTZ    NOT NULL DEFAULT NOW(),
    updated_at           TIMESTAMPTZ    NOT NULL DEFAULT NOW(),
    deleted_at           TIMESTAMPTZ
);
CREATE INDEX idx_patients_clinic     ON patients(clinic_id)                             WHERE deleted_at IS NULL;
CREATE INDEX idx_patients_phone      ON patients(clinic_id, phone)                      WHERE deleted_at IS NULL;
CREATE INDEX idx_patients_doc        ON patients(clinic_id, document_number)            WHERE deleted_at IS NULL AND document_number IS NOT NULL;
CREATE INDEX idx_patients_status     ON patients(clinic_id, status)                     WHERE deleted_at IS NULL;
CREATE INDEX idx_patients_last_visit ON patients(clinic_id, last_visit_at)              WHERE deleted_at IS NULL;
CREATE INDEX idx_patients_fts        ON patients USING GIN(
    to_tsvector('spanish', coalesce(first_name,'') || ' ' || coalesce(last_name,''))
);
CREATE INDEX idx_patients_trgm ON patients USING GIN(
    (first_name || ' ' || last_name) gin_trgm_ops
);
SELECT fn_create_updated_at_trigger('patients');

-- ── Conversiones de programa de referidos ─────────────────────────────────
-- FK invoice_id es diferida; se agrega al final del módulo de facturación
CREATE TABLE referral_conversions (
    id                 UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id          UUID        NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    referrer_id        UUID        NOT NULL REFERENCES patients(id),
    referred_id        UUID        NOT NULL REFERENCES patients(id),
    converted_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    benefit_amount     DECIMAL(12,2),
    benefit_applied_at TIMESTAMPTZ,
    invoice_id         UUID,                                      -- FK → invoices (FK al final)
    UNIQUE(clinic_id, referred_id)
);
CREATE INDEX idx_referral_conv_referrer ON referral_conversions(referrer_id);


-- ─────────────────────────────────────────────────────────────────────────────
-- 5. MÓDULO: AGENDAMIENTO
-- ─────────────────────────────────────────────────────────────────────────────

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
    -- ── Recordatorios multicapa ────────────────────────────────────
    reminder_72h_sent_at     TIMESTAMPTZ,
    reminder_24h_sent_at     TIMESTAMPTZ,
    reminder_2h_sent_at      TIMESTAMPTZ,
    confirmed_at             TIMESTAMPTZ,
    -- ── NPS post-cita ─────────────────────────────────────────────
    nps_sent_at              TIMESTAMPTZ,
    nps_score                SMALLINT           CHECK (nps_score BETWEEN 0 AND 10),
    nps_comment              TEXT,
    -- ── Flags ─────────────────────────────────────────────────────
    is_emergency             BOOLEAN            NOT NULL DEFAULT FALSE,
    is_first_visit           BOOLEAN            NOT NULL DEFAULT FALSE,
    is_recurring             BOOLEAN            NOT NULL DEFAULT FALSE,
    recurring_parent_id      UUID               REFERENCES appointments(id),
    -- ── Check-in digital por QR/PIN ────────────────────────────────
    checkin_token            VARCHAR(64)        UNIQUE,
    checkin_token_expires_at TIMESTAMPTZ,
    -- ── Vínculo con agente ─────────────────────────────────────────
    agent_task_id            UUID,                               -- FK → agent_tasks (al final del módulo)
    metadata                 JSONB              NOT NULL DEFAULT '{}',
    created_by               UUID               REFERENCES users(id),
    created_at               TIMESTAMPTZ        NOT NULL DEFAULT NOW(),
    updated_at               TIMESTAMPTZ        NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_appointment_times CHECK (ends_at > scheduled_at)
);
CREATE INDEX idx_appt_clinic        ON appointments(clinic_id);
CREATE INDEX idx_appt_patient       ON appointments(patient_id);
CREATE INDEX idx_appt_dentist_date  ON appointments(dentist_id,  scheduled_at);
CREATE INDEX idx_appt_branch_date   ON appointments(branch_id,   scheduled_at);
CREATE INDEX idx_appt_status        ON appointments(clinic_id,   status);
CREATE INDEX idx_appt_reminders     ON appointments(clinic_id,   scheduled_at)
    WHERE status IN ('SCHEDULED','CONFIRMED') AND reminder_24h_sent_at IS NULL;
SELECT fn_create_updated_at_trigger('appointments');

-- ── Lista de espera ────────────────────────────────────────────────────────
CREATE TABLE waitlist_entries (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID        NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    branch_id       UUID        NOT NULL REFERENCES branches(id),
    patient_id      UUID        NOT NULL REFERENCES patients(id),
    dentist_id      UUID        REFERENCES users(id),
    treatment_id    UUID        REFERENCES treatment_catalog(id),
    preferred_dates DATERANGE,
    preferred_times JSONB,                                       -- [{day_of_week, start_time, end_time}]
    priority        SMALLINT    NOT NULL DEFAULT 5,
    notes           TEXT,
    notified_at     TIMESTAMPTZ,
    booked_at       TIMESTAMPTZ,
    status          VARCHAR(20) NOT NULL DEFAULT 'WAITING',      -- WAITING|NOTIFIED|BOOKED|EXPIRED
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_waitlist_clinic ON waitlist_entries(clinic_id, status);
SELECT fn_create_updated_at_trigger('waitlist_entries');


-- ─────────────────────────────────────────────────────────────────────────────
-- 6. MÓDULO: HISTORIA CLÍNICA ELECTRÓNICA
-- ─────────────────────────────────────────────────────────────────────────────

-- REGLA: append-only para registros firmados (is_signed = TRUE no se modifica)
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
    odontogram      JSONB   NOT NULL DEFAULT '{}',               -- estado por pieza dental (32 piezas)
    is_signed       BOOLEAN NOT NULL DEFAULT FALSE,
    signed_at       TIMESTAMPTZ,
    signed_by       UUID    REFERENCES users(id),
    signed_hash     TEXT,                                        -- SHA-256 del contenido firmado
    ai_insights     JSONB,
    ai_summary      TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_clinical_records_patient ON clinical_records(patient_id);
CREATE INDEX idx_clinical_records_clinic  ON clinical_records(clinic_id);
CREATE INDEX idx_clinical_records_appt    ON clinical_records(appointment_id) WHERE appointment_id IS NOT NULL;
SELECT fn_create_updated_at_trigger('clinical_records');

-- Evoluciones clínicas — append-only, sin updated_at intencional
CREATE TABLE clinical_record_evolutions (
    id                 UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id          UUID    NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    clinical_record_id UUID    NOT NULL REFERENCES clinical_records(id),
    dentist_id         UUID    NOT NULL REFERENCES users(id),
    notes              TEXT    NOT NULL,
    odontogram_delta   JSONB,                                    -- cambios incrementales por pieza
    vitals             JSONB,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_clinical_evolutions_record ON clinical_record_evolutions(clinical_record_id);

-- Planes de tratamiento multi-fase
CREATE TABLE treatment_plans (
    id                 UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id          UUID         NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    patient_id         UUID         NOT NULL REFERENCES patients(id),
    clinical_record_id UUID         REFERENCES clinical_records(id),
    dentist_id         UUID         NOT NULL REFERENCES users(id),
    title              VARCHAR(255) NOT NULL,
    total_estimated    DECIMAL(12,2) NOT NULL DEFAULT 0,
    total_completed    DECIMAL(12,2) NOT NULL DEFAULT 0,
    status             VARCHAR(20)  NOT NULL DEFAULT 'DRAFT',    -- DRAFT|ACTIVE|COMPLETED|CANCELLED
    approved_at        TIMESTAMPTZ,
    completed_at       TIMESTAMPTZ,
    notes              TEXT,
    created_at         TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_treatment_plans_patient ON treatment_plans(patient_id);
CREATE INDEX idx_treatment_plans_clinic  ON treatment_plans(clinic_id, status);
SELECT fn_create_updated_at_trigger('treatment_plans');

-- Ítems del plan de tratamiento
CREATE TABLE treatment_plan_items (
    id                UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id         UUID          NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    treatment_plan_id UUID          NOT NULL REFERENCES treatment_plans(id) ON DELETE CASCADE,
    treatment_id      UUID          NOT NULL REFERENCES treatment_catalog(id),
    tooth_number      SMALLINT,
    quantity          SMALLINT      NOT NULL DEFAULT 1,
    unit_price        DECIMAL(12,2) NOT NULL,
    discount          DECIMAL(12,2) NOT NULL DEFAULT 0,
    total_price       DECIMAL(12,2) NOT NULL,
    phase             SMALLINT      NOT NULL DEFAULT 1,
    priority          SMALLINT      NOT NULL DEFAULT 5,
    status            VARCHAR(20)   NOT NULL DEFAULT 'PENDING',  -- PENDING|IN_PROGRESS|COMPLETED|CANCELLED
    appointment_id    UUID          REFERENCES appointments(id),
    notes             TEXT,
    created_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_tp_items_plan ON treatment_plan_items(treatment_plan_id);
SELECT fn_create_updated_at_trigger('treatment_plan_items');

-- Consentimientos informados digitales
CREATE TABLE consents (
    id                 UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id          UUID        NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    patient_id         UUID        NOT NULL REFERENCES patients(id),
    clinical_record_id UUID        REFERENCES clinical_records(id),
    treatment_plan_id  UUID        REFERENCES treatment_plans(id),
    type               VARCHAR(50) NOT NULL,                     -- GENERAL|TREATMENT|XRAY|DATA_PRIVACY
    template_id        VARCHAR(100),
    content_hash       TEXT        NOT NULL,                     -- SHA-256 del texto firmado
    signed_at          TIMESTAMPTZ,
    signature_method   VARCHAR(20),                              -- BIOMETRIC|SMS_OTP|DIGITAL
    otp_verified       BOOLEAN     NOT NULL DEFAULT FALSE,
    ip_address         INET,
    user_agent         TEXT,
    storage_key        TEXT,                                     -- MinIO/S3 key del PDF firmado
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_consents_patient ON consents(patient_id);
CREATE INDEX idx_consents_clinic  ON consents(clinic_id);

-- Prescripciones digitales
CREATE TABLE prescriptions (
    id                 UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id          UUID         NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    clinical_record_id UUID         NOT NULL REFERENCES clinical_records(id),
    dentist_id         UUID         NOT NULL REFERENCES users(id),
    patient_id         UUID         NOT NULL REFERENCES patients(id),
    drug_name          VARCHAR(255) NOT NULL,
    dosage             VARCHAR(100) NOT NULL,
    frequency          VARCHAR(100) NOT NULL,
    duration           VARCHAR(100),
    instructions       TEXT,
    is_controlled      BOOLEAN      NOT NULL DEFAULT FALSE,
    allergy_checked    BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at         TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_prescriptions_patient ON prescriptions(patient_id);
CREATE INDEX idx_prescriptions_record  ON prescriptions(clinical_record_id);

-- Archivos clínicos (radiografías, fotos intraorales, documentos)
CREATE TABLE clinical_attachments (
    id                 UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id          UUID         NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    clinical_record_id UUID         NOT NULL REFERENCES clinical_records(id),
    appointment_id     UUID         REFERENCES appointments(id),
    dentist_id         UUID         NOT NULL REFERENCES users(id),
    file_type          VARCHAR(50)  NOT NULL,                    -- XRAY|PHOTO|DOCUMENT
    mime_type          VARCHAR(100) NOT NULL,
    file_name          VARCHAR(255) NOT NULL,
    storage_key        TEXT         NOT NULL,                    -- MinIO/S3 path cifrado
    file_size_bytes    BIGINT,
    tooth_number       SMALLINT,
    notes              TEXT,
    ai_analysis        JSONB,                                    -- resultado DiagnosticAgent
    is_encrypted       BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at         TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_clinical_attach_record ON clinical_attachments(clinical_record_id);
CREATE INDEX idx_clinical_attach_type   ON clinical_attachments(clinic_id, file_type);

-- Embeddings semánticos para búsqueda por contexto clínico (pgvector)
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
CREATE INDEX idx_clinical_embeddings_ivf ON clinical_embeddings
    USING ivfflat(embedding vector_cosine_ops) WITH (lists = 100);


-- ─────────────────────────────────────────────────────────────────────────────
-- 7. MÓDULO: FACTURACIÓN Y COBROS
-- ─────────────────────────────────────────────────────────────────────────────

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
    -- ── Facturación electrónica (DIAN/SAT) ────────────────────────
    electronic_invoice_id   VARCHAR(100),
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
CREATE INDEX idx_invoices_patient ON invoices(patient_id);
SELECT fn_create_updated_at_trigger('invoices');

-- FK diferida: referral_conversions → invoices
ALTER TABLE referral_conversions ADD CONSTRAINT fk_referral_conv_invoice
    FOREIGN KEY (invoice_id) REFERENCES invoices(id);

-- Ítems de factura
CREATE TABLE invoice_items (
    id           UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id    UUID          NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    invoice_id   UUID          NOT NULL REFERENCES invoices(id) ON DELETE CASCADE,
    treatment_id UUID          REFERENCES treatment_catalog(id),
    description  VARCHAR(500)  NOT NULL,
    tooth_number SMALLINT,
    quantity     SMALLINT      NOT NULL DEFAULT 1,
    unit_price   DECIMAL(12,2) NOT NULL,
    discount     DECIMAL(12,2) NOT NULL DEFAULT 0,
    tax_rate     DECIMAL(5,4)  NOT NULL DEFAULT 0,
    tax_amount   DECIMAL(12,2) NOT NULL DEFAULT 0,
    total        DECIMAL(12,2) NOT NULL,
    created_at   TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_invoice_items_invoice ON invoice_items(invoice_id);

-- Pagos
CREATE TABLE payments (
    id                 UUID           PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id          UUID           NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    invoice_id         UUID           NOT NULL REFERENCES invoices(id),
    patient_id         UUID           NOT NULL REFERENCES patients(id),
    amount             DECIMAL(12,2)  NOT NULL CHECK (amount > 0),
    currency           CHAR(3)        NOT NULL DEFAULT 'COP',
    method             payment_method NOT NULL,
    status             VARCHAR(20)    NOT NULL DEFAULT 'PENDING', -- PENDING|COMPLETED|FAILED|REFUNDED
    psp_provider       VARCHAR(50),                              -- STRIPE|WOMPI|MERCADOPAGO|MANUAL
    psp_transaction_id VARCHAR(255),
    psp_response       JSONB,
    authorization_code VARCHAR(100),
    receipt_url        TEXT,
    installment_id     UUID,                                     -- FK → payment_plan_installments (al final)
    processed_at       TIMESTAMPTZ,
    failed_at          TIMESTAMPTZ,
    refunded_at        TIMESTAMPTZ,
    refunded_amount    DECIMAL(12,2)  NOT NULL DEFAULT 0,
    refund_reason      TEXT,
    received_by        UUID           REFERENCES users(id),
    created_at         TIMESTAMPTZ    NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMPTZ    NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_payments_invoice ON payments(invoice_id);
CREATE INDEX idx_payments_patient ON payments(patient_id);
CREATE INDEX idx_payments_status  ON payments(clinic_id, status, created_at);
SELECT fn_create_updated_at_trigger('payments');

-- Planes de pago en cuotas
CREATE TABLE payment_plans (
    id                 UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id          UUID        NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    invoice_id         UUID        NOT NULL REFERENCES invoices(id),
    patient_id         UUID        NOT NULL REFERENCES patients(id),
    total_amount       DECIMAL(12,2) NOT NULL,
    installments       SMALLINT    NOT NULL CHECK (installments > 1),
    installment_amount DECIMAL(12,2) NOT NULL,
    frequency          VARCHAR(20) NOT NULL DEFAULT 'MONTHLY',   -- WEEKLY|BIWEEKLY|MONTHLY
    first_due_date     DATE        NOT NULL,
    auto_charge        BOOLEAN     NOT NULL DEFAULT FALSE,
    payment_token      TEXT,                                     -- token PSP para cobro automático
    status             VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
    completed_at       TIMESTAMPTZ,
    cancelled_at       TIMESTAMPTZ,
    notes              TEXT,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_payment_plans_invoice ON payment_plans(invoice_id);
SELECT fn_create_updated_at_trigger('payment_plans');

-- Cuotas individuales del plan
CREATE TABLE payment_plan_installments (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id      UUID        NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    plan_id        UUID        NOT NULL REFERENCES payment_plans(id) ON DELETE CASCADE,
    installment_no SMALLINT    NOT NULL,
    due_date       DATE        NOT NULL,
    amount         DECIMAL(12,2) NOT NULL,
    status         VARCHAR(20) NOT NULL DEFAULT 'PENDING',       -- PENDING|PAID|FAILED|SKIPPED
    paid_at        TIMESTAMPTZ,
    payment_id     UUID        REFERENCES payments(id),
    retry_count    SMALLINT    NOT NULL DEFAULT 0,
    next_retry_at  TIMESTAMPTZ,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(plan_id, installment_no)
);
CREATE INDEX idx_installments_due ON payment_plan_installments(clinic_id, due_date)
    WHERE status = 'PENDING';
SELECT fn_create_updated_at_trigger('payment_plan_installments');

-- FK diferida: payments → payment_plan_installments
ALTER TABLE payments ADD CONSTRAINT fk_payments_installment
    FOREIGN KEY (installment_id) REFERENCES payment_plan_installments(id);

-- Reclamaciones a seguros
CREATE TABLE insurance_claims (
    id              UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID          NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    invoice_id      UUID          NOT NULL REFERENCES invoices(id),
    patient_id      UUID          NOT NULL REFERENCES patients(id),
    provider_name   VARCHAR(255)  NOT NULL,
    policy_number   VARCHAR(100)  NOT NULL,
    claimed_amount  DECIMAL(12,2) NOT NULL,
    approved_amount DECIMAL(12,2),
    status          VARCHAR(30)   NOT NULL DEFAULT 'DRAFT',       -- DRAFT|SUBMITTED|APPROVED|REJECTED|PAID
    submitted_at    TIMESTAMPTZ,
    response_at     TIMESTAMPTZ,
    paid_at         TIMESTAMPTZ,
    rejection_reason TEXT,
    documents       JSONB         NOT NULL DEFAULT '[]',
    notes           TEXT,
    created_at      TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_insurance_claims_invoice ON insurance_claims(invoice_id);
CREATE INDEX idx_insurance_claims_status  ON insurance_claims(clinic_id, status);
SELECT fn_create_updated_at_trigger('insurance_claims');

-- Actividades de cobro (historial de intentos manuales y AI)
CREATE TABLE collection_activities (
    id           UUID                 PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id    UUID                 NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    invoice_id   UUID                 NOT NULL REFERENCES invoices(id),
    patient_id   UUID                 NOT NULL REFERENCES patients(id),
    type         VARCHAR(30)          NOT NULL,                  -- EMAIL|SMS|WHATSAPP|CALL|AI_OUTREACH
    channel      notification_channel,
    subject      VARCHAR(255),
    body         TEXT,
    status       VARCHAR(20)          NOT NULL DEFAULT 'QUEUED',
    ai_generated BOOLEAN              NOT NULL DEFAULT FALSE,
    performed_by UUID                 REFERENCES users(id),      -- NULL = AI Agent
    performed_at TIMESTAMPTZ          NOT NULL DEFAULT NOW(),
    response     TEXT,
    response_at  TIMESTAMPTZ,
    external_id  VARCHAR(255),
    created_at   TIMESTAMPTZ          NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_collection_acts_invoice ON collection_activities(invoice_id);
CREATE INDEX idx_collection_acts_clinic  ON collection_activities(clinic_id, performed_at);


-- ─────────────────────────────────────────────────────────────────────────────
-- 8. MÓDULO: INVENTARIO Y PROVEEDORES
-- ─────────────────────────────────────────────────────────────────────────────

CREATE TABLE suppliers (
    id             UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id      UUID         NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    name           VARCHAR(255) NOT NULL,
    tax_id         VARCHAR(50),
    contact_name   VARCHAR(255),
    email          VARCHAR(255),
    phone          VARCHAR(20),
    payment_terms  VARCHAR(100),
    lead_time_days SMALLINT     NOT NULL DEFAULT 7,
    rating         DECIMAL(3,2),
    notes          TEXT,
    is_active      BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at     TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    deleted_at     TIMESTAMPTZ
);
CREATE INDEX idx_suppliers_clinic ON suppliers(clinic_id) WHERE deleted_at IS NULL AND is_active;
SELECT fn_create_updated_at_trigger('suppliers');

-- Catálogo de productos / insumos
CREATE TABLE products (
    id              UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID          NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    supplier_id     UUID          REFERENCES suppliers(id),
    sku             VARCHAR(100),
    barcode         VARCHAR(100),
    name            VARCHAR(255)  NOT NULL,
    category        VARCHAR(100),
    unit_of_measure VARCHAR(30)   NOT NULL DEFAULT 'UNIT',
    unit_cost       DECIMAL(12,2) NOT NULL DEFAULT 0,
    min_stock       DECIMAL(12,3) NOT NULL DEFAULT 0,
    max_stock       DECIMAL(12,3),
    reorder_point   DECIMAL(12,3) NOT NULL DEFAULT 0,
    reorder_qty     DECIMAL(12,3),
    requires_lot    BOOLEAN       NOT NULL DEFAULT FALSE,
    requires_expiry BOOLEAN       NOT NULL DEFAULT FALSE,
    is_critical     BOOLEAN       NOT NULL DEFAULT FALSE,        -- stockout detiene tratamientos
    is_active       BOOLEAN       NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    deleted_at      TIMESTAMPTZ,
    UNIQUE(clinic_id, sku)
);
CREATE INDEX idx_products_clinic  ON products(clinic_id)         WHERE deleted_at IS NULL AND is_active;
CREATE INDEX idx_products_barcode ON products(clinic_id, barcode) WHERE barcode IS NOT NULL;
SELECT fn_create_updated_at_trigger('products');

-- Ubicaciones físicas de stock (bodegas/armarios por sede)
CREATE TABLE stock_locations (
    id          UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id   UUID         NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    branch_id   UUID         NOT NULL REFERENCES branches(id),
    name        VARCHAR(100) NOT NULL,
    description TEXT,
    is_active   BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    UNIQUE(clinic_id, branch_id, name)
);
SELECT fn_create_updated_at_trigger('stock_locations');

-- Niveles de stock actuales por producto y ubicación
CREATE TABLE stock_levels (
    id            UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id     UUID          NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    product_id    UUID          NOT NULL REFERENCES products(id)       ON DELETE CASCADE,
    location_id   UUID          NOT NULL REFERENCES stock_locations(id),
    quantity      DECIMAL(12,3) NOT NULL DEFAULT 0,
    reserved_qty  DECIMAL(12,3) NOT NULL DEFAULT 0,
    available_qty DECIMAL(12,3) GENERATED ALWAYS AS (quantity - reserved_qty) STORED,
    updated_at    TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    UNIQUE(product_id, location_id)
);
CREATE INDEX idx_stock_levels_clinic ON stock_levels(clinic_id);
CREATE INDEX idx_stock_levels_low    ON stock_levels(clinic_id, product_id)
    WHERE available_qty <= 0;

-- Movimientos de stock (trazabilidad completa)
CREATE TABLE stock_movements (
    id                UUID                PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id         UUID                NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    product_id        UUID                NOT NULL REFERENCES products(id),
    location_id       UUID                NOT NULL REFERENCES stock_locations(id),
    movement_type     stock_movement_type NOT NULL,
    quantity          DECIMAL(12,3)       NOT NULL,               -- positivo=entrada, negativo=salida
    unit_cost         DECIMAL(12,2)       NOT NULL DEFAULT 0,
    lot_number        VARCHAR(100),
    expiry_date       DATE,
    reference_type    VARCHAR(50),                                -- APPOINTMENT|PURCHASE_ORDER|ADJUSTMENT
    reference_id      UUID,
    appointment_id    UUID                REFERENCES appointments(id),
    purchase_order_id UUID,                                      -- FK → purchase_orders (al final)
    performed_by      UUID                REFERENCES users(id),
    notes             TEXT,
    created_at        TIMESTAMPTZ         NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_stock_movements_product ON stock_movements(product_id);
CREATE INDEX idx_stock_movements_date    ON stock_movements(clinic_id, created_at);

-- Órdenes de compra
CREATE TABLE purchase_orders (
    id               UUID                  PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id        UUID                  NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    branch_id        UUID                  NOT NULL REFERENCES branches(id),
    supplier_id      UUID                  NOT NULL REFERENCES suppliers(id),
    po_number        VARCHAR(50)           NOT NULL,
    status           purchase_order_status NOT NULL DEFAULT 'DRAFT',
    subtotal         DECIMAL(12,2)         NOT NULL DEFAULT 0,
    total            DECIMAL(12,2)         NOT NULL DEFAULT 0,
    currency         CHAR(3)               NOT NULL DEFAULT 'COP',
    expected_date    DATE,
    received_date    DATE,
    ai_generated     BOOLEAN               NOT NULL DEFAULT FALSE,
    notes            TEXT,
    approved_by      UUID                  REFERENCES users(id),
    approved_at      TIMESTAMPTZ,
    rejection_reason TEXT,
    created_by       UUID                  REFERENCES users(id),
    created_at       TIMESTAMPTZ           NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ           NOT NULL DEFAULT NOW(),
    UNIQUE(clinic_id, po_number)
);
CREATE INDEX idx_purchase_orders_clinic ON purchase_orders(clinic_id, status);
SELECT fn_create_updated_at_trigger('purchase_orders');

-- Ítems de la OC
CREATE TABLE purchase_order_items (
    id                UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id         UUID          NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    purchase_order_id UUID          NOT NULL REFERENCES purchase_orders(id) ON DELETE CASCADE,
    product_id        UUID          NOT NULL REFERENCES products(id),
    quantity_ordered  DECIMAL(12,3) NOT NULL,
    quantity_received DECIMAL(12,3) NOT NULL DEFAULT 0,
    unit_cost         DECIMAL(12,2) NOT NULL,
    total_cost        DECIMAL(12,2) NOT NULL,
    lot_number        VARCHAR(100),
    expiry_date       DATE,
    created_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_po_items_po ON purchase_order_items(purchase_order_id);
SELECT fn_create_updated_at_trigger('purchase_order_items');

-- FK diferida: stock_movements → purchase_orders
ALTER TABLE stock_movements ADD CONSTRAINT fk_stock_movements_po
    FOREIGN KEY (purchase_order_id) REFERENCES purchase_orders(id);


-- ─────────────────────────────────────────────────────────────────────────────
-- 9. MÓDULO: AGENTES (AaaS — Agent-as-a-Service)
-- ─────────────────────────────────────────────────────────────────────────────

-- ── Tabla central de tareas de agente ─────────────────────────────────────
-- Toda acción de un agente es persistida aquí ANTES de ejecutarse (Outbox)
CREATE TABLE agent_tasks (
    id             UUID              PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id      UUID              NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    agent_name     VARCHAR(50)       NOT NULL,                   -- scheduler|collector|inventory|diagnostic|marketing|analytics
    task_type      VARCHAR(100)      NOT NULL,
    status         agent_task_status NOT NULL DEFAULT 'PENDING',
    priority       VARCHAR(20)       NOT NULL DEFAULT 'NORMAL',  -- LOW|NORMAL|HIGH|CRITICAL
    input          JSONB             NOT NULL,
    output         JSONB,
    execution_plan JSONB,                                        -- []PlannedAction
    actions        JSONB             NOT NULL DEFAULT '[]',      -- []AgentAction ejecutados (ciclo ReAct)
    reflections    JSONB             NOT NULL DEFAULT '[]',
    escalation_info JSONB,                                       -- EscalationInfo si aplica
    retry_count    INT               NOT NULL DEFAULT 0,
    max_retries    INT               NOT NULL DEFAULT 3,
    tokens_used    INT               NOT NULL DEFAULT 0,
    cost_usd       DECIMAL(10,6),
    correlation_id VARCHAR(100),                                 -- vincula con evento de dominio
    scheduled_at   TIMESTAMPTZ,
    started_at     TIMESTAMPTZ,
    completed_at   TIMESTAMPTZ,
    deadline       TIMESTAMPTZ,
    created_at     TIMESTAMPTZ       NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ       NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_agent_tasks_clinic_agent ON agent_tasks(clinic_id, agent_name);
CREATE INDEX idx_agent_tasks_status       ON agent_tasks(status, scheduled_at)
    WHERE status IN ('PENDING','QUEUED');
CREATE INDEX idx_agent_tasks_correlation  ON agent_tasks(correlation_id)
    WHERE correlation_id IS NOT NULL;
SELECT fn_create_updated_at_trigger('agent_tasks');

-- FK diferida: appointments → agent_tasks
ALTER TABLE appointments ADD CONSTRAINT fk_appointments_agent_task
    FOREIGN KEY (agent_task_id) REFERENCES agent_tasks(id);

-- ── Memoria persistente de agentes (short-term + long-term via vector) ─────
CREATE TABLE agent_memory (
    id           UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id    UUID         NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    agent_name   VARCHAR(50)  NOT NULL,
    subject_id   VARCHAR(100) NOT NULL,                          -- patient_id, clinic_id, invoice_id…
    subject_type VARCHAR(50)  NOT NULL,                          -- patient|clinic|invoice
    short_term   JSONB        NOT NULL DEFAULT '{}',             -- estado sesión actual
    updated_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    UNIQUE(clinic_id, agent_name, subject_id, subject_type)
);

-- Entradas de memoria de largo plazo con embeddings
CREATE TABLE agent_memory_entries (
    id         UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    memory_id  UUID    NOT NULL REFERENCES agent_memory(id) ON DELETE CASCADE,
    content    TEXT    NOT NULL,
    embedding  vector(1536),                                     -- text-embedding-3-large
    metadata   JSONB   NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_agent_memory_ivf ON agent_memory_entries
    USING ivfflat(embedding vector_cosine_ops) WITH (lists = 100);

-- ── SchedulerAgent — sesiones de conversación de agendamiento ─────────────
CREATE TABLE booking_sessions (
    id               UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id        UUID        NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    agent_task_id    UUID        NOT NULL REFERENCES agent_tasks(id),
    patient_phone    VARCHAR(20) NOT NULL,
    patient_id       UUID        REFERENCES patients(id),
    channel          VARCHAR(20) NOT NULL,                       -- WHATSAPP|SMS|WEB_WIDGET
    conversation_log JSONB       NOT NULL DEFAULT '[]',          -- [{role, content, tool_calls, ts}]
    intent_detected  VARCHAR(50),                                -- BOOK|CANCEL|RESCHEDULE|INFO|EMERGENCY
    proposed_slots   JSONB,
    selected_slot    JSONB,
    appointment_id   UUID        REFERENCES appointments(id),
    status           VARCHAR(30) NOT NULL DEFAULT 'ACTIVE',      -- ACTIVE|CONFIRMED|CANCELLED|ESCALATED|EXPIRED
    escalated_at     TIMESTAMPTZ,
    expires_at       TIMESTAMPTZ NOT NULL,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_booking_sessions_phone ON booking_sessions(clinic_id, patient_phone)
    WHERE status = 'ACTIVE';

-- ── CollectorAgent — campañas de cobranza inteligente ─────────────────────
CREATE TABLE collection_campaigns (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id       UUID        NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    agent_task_id   UUID        REFERENCES agent_tasks(id),
    invoice_id      UUID        NOT NULL REFERENCES invoices(id),
    patient_id      UUID        NOT NULL REFERENCES patients(id),
    aging_days      INT         NOT NULL,
    strategy        JSONB       NOT NULL,                        -- {tone, channels, max_attempts, offer_plan}
    activities      JSONB       NOT NULL DEFAULT '[]',
    status          VARCHAR(30) NOT NULL DEFAULT 'ACTIVE',       -- ACTIVE|RESOLVED|ESCALATED|PAUSED
    payment_plan_id UUID        REFERENCES payment_plans(id),
    escalated_at    TIMESTAMPTZ,
    resolved_at     TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(clinic_id, invoice_id)
);
SELECT fn_create_updated_at_trigger('collection_campaigns');

-- ── DiagnosticAgent — análisis de radiografías con IA ─────────────────────
-- REGLA-04: disclaimer es inmutable y obligatorio — Value Object
CREATE TABLE xray_analyses (
    id               UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id        UUID         NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    agent_task_id    UUID         NOT NULL REFERENCES agent_tasks(id),
    attachment_id    UUID         NOT NULL REFERENCES clinical_attachments(id),
    patient_id       UUID         NOT NULL REFERENCES patients(id),
    dentist_id       UUID         NOT NULL REFERENCES users(id),
    findings         JSONB        NOT NULL DEFAULT '[]',         -- [{tooth, finding, confidence}]
    confidence       DECIMAL(4,3),
    disclaimer       TEXT         NOT NULL,                      -- SIEMPRE presente, nunca vacío
    agent_version    VARCHAR(50),
    model_used       VARCHAR(100),
    validated_by     UUID         REFERENCES users(id),
    validated_at     TIMESTAMPTZ,
    validation_notes TEXT,
    created_at       TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_xray_analyses_patient ON xray_analyses(patient_id);

-- ── AnalyticsAgent — consultas en lenguaje natural (Text-to-SQL) ──────────
-- REGLA-05: solo SELECT, siempre filtro por clinic_id, solo read-replica
CREATE TABLE nl_queries (
    id            UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id     UUID         NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    agent_task_id UUID         NOT NULL REFERENCES agent_tasks(id),
    user_id       UUID         NOT NULL REFERENCES users(id),
    question      TEXT         NOT NULL,
    generated_sql TEXT,                                          -- auditado, solo SELECT validado
    sql_validated BOOLEAN      NOT NULL DEFAULT FALSE,
    answer        TEXT,
    chart_data    JSONB,
    confidence    DECIMAL(4,3),
    tokens_used   INT,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- ── Feature flags de agentes por tenant / plan ────────────────────────────
CREATE TABLE agent_feature_flags (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id  UUID        NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    agent_name VARCHAR(50) NOT NULL,
    enabled    BOOLEAN     NOT NULL DEFAULT FALSE,
    config     JSONB       NOT NULL DEFAULT '{}',                -- {limits, schedule, tone, shadow_mode}
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(clinic_id, agent_name)
);


-- ─────────────────────────────────────────────────────────────────────────────
-- 10. MÓDULO: COMUNICACIONES Y MARKETING (CRM)
-- ─────────────────────────────────────────────────────────────────────────────

-- Log completo de notificaciones enviadas/recibidas
CREATE TABLE notification_log (
    id            UUID                 PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id     UUID                 NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    patient_id    UUID                 REFERENCES patients(id),
    channel       notification_channel NOT NULL,
    direction     VARCHAR(10)          NOT NULL DEFAULT 'OUTBOUND', -- OUTBOUND|INBOUND
    event_type    VARCHAR(100)         NOT NULL,
    subject       TEXT,
    body          TEXT                 NOT NULL,
    status        VARCHAR(20)          NOT NULL DEFAULT 'QUEUED',
    external_id   VARCHAR(255),                                  -- ID del proveedor (Twilio, SendGrid…)
    sent_at       TIMESTAMPTZ,
    delivered_at  TIMESTAMPTZ,
    read_at       TIMESTAMPTZ,
    failed_at     TIMESTAMPTZ,
    error_message TEXT,
    created_at    TIMESTAMPTZ          NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_notification_log_patient ON notification_log(patient_id);
CREATE INDEX idx_notification_log_clinic  ON notification_log(clinic_id, created_at);

-- Campañas de marketing multicanal
CREATE TABLE campaigns (
    id               UUID                   PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id        UUID                   NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    name             VARCHAR(255)           NOT NULL,
    type             VARCHAR(30)            NOT NULL,            -- ONE_TIME|RECURRING|TRIGGERED|AB_TEST
    status           VARCHAR(20)            NOT NULL DEFAULT 'DRAFT',
    segment_criteria JSONB                  NOT NULL DEFAULT '{}',
    channels         notification_channel[] NOT NULL,
    template_a       TEXT                   NOT NULL,
    template_b       TEXT,                                       -- variante A/B
    winner_template  TEXT,                                       -- resultado A/B
    scheduled_at     TIMESTAMPTZ,
    sent_count       INT                    NOT NULL DEFAULT 0,
    delivered_count  INT                    NOT NULL DEFAULT 0,
    opened_count     INT                    NOT NULL DEFAULT 0,
    converted_count  INT                    NOT NULL DEFAULT 0,
    ai_generated     BOOLEAN                NOT NULL DEFAULT FALSE,
    created_by       UUID                   REFERENCES users(id),
    created_at       TIMESTAMPTZ            NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ            NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_campaigns_clinic ON campaigns(clinic_id, status);
SELECT fn_create_updated_at_trigger('campaigns');

-- Respuestas NPS post-cita
CREATE TABLE nps_responses (
    id             UUID                 PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id      UUID                 NOT NULL REFERENCES clinics(id) ON DELETE CASCADE,
    patient_id     UUID                 NOT NULL REFERENCES patients(id),
    appointment_id UUID                 REFERENCES appointments(id),
    score          SMALLINT             NOT NULL CHECK (score BETWEEN 0 AND 10),
    comment        TEXT,
    channel        notification_channel NOT NULL,
    responded_at   TIMESTAMPTZ          NOT NULL DEFAULT NOW(),
    created_at     TIMESTAMPTZ          NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_nps_clinic ON nps_responses(clinic_id, responded_at);


-- ─────────────────────────────────────────────────────────────────────────────
-- 11. TRANSACTIONAL OUTBOX (EDA — Event-Driven Architecture)
-- ─────────────────────────────────────────────────────────────────────────────

-- REGLA-06: todo AgentTask se persiste aquí ANTES de enviarse al runner
-- El worker de Watermill lee y publica; si falla se reintenta desde la DB
CREATE TABLE outbox_events (
    id             UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    clinic_id      UUID,                                         -- NULL para eventos de plataforma
    aggregate_type VARCHAR(100)  NOT NULL,
    aggregate_id   UUID          NOT NULL,
    event_type     VARCHAR(200)  NOT NULL,                       -- dental.core.billing.invoice_overdue
    payload        JSONB         NOT NULL,
    headers        JSONB         NOT NULL DEFAULT '{}',
    status         outbox_status NOT NULL DEFAULT 'PENDING',
    attempts       INT           NOT NULL DEFAULT 0,
    next_retry_at  TIMESTAMPTZ,
    processed_at   TIMESTAMPTZ,
    created_at     TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_outbox_pending ON outbox_events(status, next_retry_at)
    WHERE status = 'PENDING';


-- ─────────────────────────────────────────────────────────────────────────────
-- 12. ROW LEVEL SECURITY (RLS)
-- El contexto se inyecta en cada transacción:
--   SET LOCAL app.clinic_id = '<uuid>';
--   SET LOCAL app.role      = 'DENTIST';
-- REGLA-03: ningun agente ejecuta queries sin clinic_id en el contexto RLS.
-- ─────────────────────────────────────────────────────────────────────────────

ALTER TABLE branches                   ENABLE ROW LEVEL SECURITY;
ALTER TABLE chairs                     ENABLE ROW LEVEL SECURITY;
ALTER TABLE users                      ENABLE ROW LEVEL SECURITY;
ALTER TABLE refresh_tokens             ENABLE ROW LEVEL SECURITY;
ALTER TABLE work_schedules             ENABLE ROW LEVEL SECURITY;
ALTER TABLE schedule_exceptions        ENABLE ROW LEVEL SECURITY;
ALTER TABLE treatment_catalog          ENABLE ROW LEVEL SECURITY;
ALTER TABLE patients                   ENABLE ROW LEVEL SECURITY;
ALTER TABLE referral_conversions       ENABLE ROW LEVEL SECURITY;
ALTER TABLE appointments               ENABLE ROW LEVEL SECURITY;
ALTER TABLE waitlist_entries           ENABLE ROW LEVEL SECURITY;
ALTER TABLE clinical_records           ENABLE ROW LEVEL SECURITY;
ALTER TABLE clinical_record_evolutions ENABLE ROW LEVEL SECURITY;
ALTER TABLE treatment_plans            ENABLE ROW LEVEL SECURITY;
ALTER TABLE treatment_plan_items       ENABLE ROW LEVEL SECURITY;
ALTER TABLE consents                   ENABLE ROW LEVEL SECURITY;
ALTER TABLE prescriptions              ENABLE ROW LEVEL SECURITY;
ALTER TABLE clinical_attachments       ENABLE ROW LEVEL SECURITY;
ALTER TABLE clinical_embeddings        ENABLE ROW LEVEL SECURITY;
ALTER TABLE invoices                   ENABLE ROW LEVEL SECURITY;
ALTER TABLE invoice_items              ENABLE ROW LEVEL SECURITY;
ALTER TABLE payments                   ENABLE ROW LEVEL SECURITY;
ALTER TABLE payment_plans              ENABLE ROW LEVEL SECURITY;
ALTER TABLE payment_plan_installments  ENABLE ROW LEVEL SECURITY;
ALTER TABLE insurance_claims           ENABLE ROW LEVEL SECURITY;
ALTER TABLE collection_activities      ENABLE ROW LEVEL SECURITY;
ALTER TABLE suppliers                  ENABLE ROW LEVEL SECURITY;
ALTER TABLE products                   ENABLE ROW LEVEL SECURITY;
ALTER TABLE stock_locations            ENABLE ROW LEVEL SECURITY;
ALTER TABLE stock_levels               ENABLE ROW LEVEL SECURITY;
ALTER TABLE stock_movements            ENABLE ROW LEVEL SECURITY;
ALTER TABLE purchase_orders            ENABLE ROW LEVEL SECURITY;
ALTER TABLE purchase_order_items       ENABLE ROW LEVEL SECURITY;
ALTER TABLE agent_tasks                ENABLE ROW LEVEL SECURITY;
ALTER TABLE agent_memory               ENABLE ROW LEVEL SECURITY;
ALTER TABLE booking_sessions           ENABLE ROW LEVEL SECURITY;
ALTER TABLE collection_campaigns       ENABLE ROW LEVEL SECURITY;
ALTER TABLE xray_analyses              ENABLE ROW LEVEL SECURITY;
ALTER TABLE nl_queries                 ENABLE ROW LEVEL SECURITY;
ALTER TABLE agent_feature_flags        ENABLE ROW LEVEL SECURITY;
ALTER TABLE notification_log           ENABLE ROW LEVEL SECURITY;
ALTER TABLE campaigns                  ENABLE ROW LEVEL SECURITY;
ALTER TABLE nps_responses              ENABLE ROW LEVEL SECURITY;

-- Políticas estándar (clinic_id match ó SUPERADMIN bypass)
SELECT fn_create_clinic_rls_policy('branches');
SELECT fn_create_clinic_rls_policy('chairs');
SELECT fn_create_clinic_rls_policy('users');
SELECT fn_create_clinic_rls_policy('work_schedules');
SELECT fn_create_clinic_rls_policy('schedule_exceptions');
SELECT fn_create_clinic_rls_policy('treatment_catalog');
SELECT fn_create_clinic_rls_policy('patients');
SELECT fn_create_clinic_rls_policy('referral_conversions');
SELECT fn_create_clinic_rls_policy('appointments');
SELECT fn_create_clinic_rls_policy('waitlist_entries');
SELECT fn_create_clinic_rls_policy('clinical_records');
SELECT fn_create_clinic_rls_policy('clinical_record_evolutions');
SELECT fn_create_clinic_rls_policy('treatment_plans');
SELECT fn_create_clinic_rls_policy('treatment_plan_items');
SELECT fn_create_clinic_rls_policy('consents');
SELECT fn_create_clinic_rls_policy('prescriptions');
SELECT fn_create_clinic_rls_policy('clinical_attachments');
SELECT fn_create_clinic_rls_policy('clinical_embeddings');
SELECT fn_create_clinic_rls_policy('invoices');
SELECT fn_create_clinic_rls_policy('invoice_items');
SELECT fn_create_clinic_rls_policy('payments');
SELECT fn_create_clinic_rls_policy('payment_plans');
SELECT fn_create_clinic_rls_policy('payment_plan_installments');
SELECT fn_create_clinic_rls_policy('insurance_claims');
SELECT fn_create_clinic_rls_policy('collection_activities');
SELECT fn_create_clinic_rls_policy('suppliers');
SELECT fn_create_clinic_rls_policy('products');
SELECT fn_create_clinic_rls_policy('stock_locations');
SELECT fn_create_clinic_rls_policy('stock_levels');
SELECT fn_create_clinic_rls_policy('stock_movements');
SELECT fn_create_clinic_rls_policy('purchase_orders');
SELECT fn_create_clinic_rls_policy('purchase_order_items');
SELECT fn_create_clinic_rls_policy('agent_tasks');
SELECT fn_create_clinic_rls_policy('agent_memory');
SELECT fn_create_clinic_rls_policy('booking_sessions');
SELECT fn_create_clinic_rls_policy('collection_campaigns');
SELECT fn_create_clinic_rls_policy('xray_analyses');
SELECT fn_create_clinic_rls_policy('nl_queries');
SELECT fn_create_clinic_rls_policy('agent_feature_flags');
SELECT fn_create_clinic_rls_policy('notification_log');
SELECT fn_create_clinic_rls_policy('campaigns');
SELECT fn_create_clinic_rls_policy('nps_responses');

-- refresh_tokens: política por clinic_id (el user_id ya está restringido por tenant)
CREATE POLICY rls_refresh_tokens_clinic ON refresh_tokens
    USING (
        clinic_id = current_setting('app.clinic_id', TRUE)::UUID
        OR current_setting('app.role', TRUE) = 'SUPERADMIN'
    );


-- ─────────────────────────────────────────────────────────────────────────────
-- 13. ROLES DE BASE DE DATOS (Least Privilege)
-- ─────────────────────────────────────────────────────────────────────────────

-- Rol de la aplicación (API + Agent Runner + Worker)
CREATE ROLE dentalos_app NOLOGIN NOBYPASSRLS;
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES    IN SCHEMA public TO dentalos_app;
GRANT USAGE, SELECT                  ON ALL SEQUENCES IN SCHEMA public TO dentalos_app;

-- Rol de solo lectura para AnalyticsAgent (read-replica) — REGLA-05
CREATE ROLE dentalos_analytics NOLOGIN NOBYPASSRLS;
GRANT SELECT ON ALL TABLES IN SCHEMA public TO dentalos_analytics;

-- Rol para migraciones
CREATE ROLE dentalos_migrator NOLOGIN;
GRANT ALL PRIVILEGES ON ALL TABLES    IN SCHEMA public TO dentalos_migrator;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO dentalos_migrator;
GRANT CREATE ON SCHEMA public                          TO dentalos_migrator;

-- Permisos por defecto para tablas futuras (migraciones posteriores)
ALTER DEFAULT PRIVILEGES IN SCHEMA public
    GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO dentalos_app;
ALTER DEFAULT PRIVILEGES IN SCHEMA public
    GRANT SELECT ON TABLES TO dentalos_analytics;
ALTER DEFAULT PRIVILEGES IN SCHEMA public
    GRANT USAGE, SELECT ON SEQUENCES TO dentalos_app;


-- ─────────────────────────────────────────────────────────────────────────────
-- 14. VISTAS OPERACIONALES
-- ─────────────────────────────────────────────────────────────────────────────

-- Agenda del día con joins completos (usada en dashboard de recepción)
CREATE OR REPLACE VIEW v_daily_schedule AS
SELECT
    a.id,
    a.clinic_id,
    a.branch_id,
    b.name                                        AS branch_name,
    a.dentist_id,
    u.first_name || ' ' || u.last_name            AS dentist_name,
    u.color_calendar,
    a.patient_id,
    p.first_name || ' ' || p.last_name            AS patient_name,
    p.phone                                       AS patient_phone,
    a.chair_id,
    c.name                                        AS chair_name,
    a.scheduled_at,
    a.ends_at,
    a.duration_minutes,
    a.status,
    a.source,
    a.is_emergency,
    a.is_first_visit,
    a.confirmed_at,
    a.check_in_at,
    a.treatment_ids,
    a.nps_score,
    a.agent_task_id
FROM       appointments a
JOIN       branches  b ON b.id = a.branch_id
JOIN       users     u ON u.id = a.dentist_id
JOIN       patients  p ON p.id = a.patient_id
LEFT JOIN  chairs    c ON c.id = a.chair_id
WHERE a.status NOT IN ('CANCELLED','NO_SHOW');

-- Cartera vencida (CollectorAgent + dashboard financiero)
CREATE OR REPLACE VIEW v_overdue_invoices AS
SELECT
    i.id,
    i.clinic_id,
    i.number,
    i.patient_id,
    p.first_name || ' ' || p.last_name            AS patient_name,
    p.phone                                       AS patient_phone,
    i.total,
    i.paid_amount,
    i.balance_due,
    i.due_date,
    (CURRENT_DATE - i.due_date)                   AS days_overdue,
    i.collection_attempts,
    i.last_collection_attempt
FROM  invoices i
JOIN  patients p ON p.id = i.patient_id
WHERE i.status = 'OVERDUE'
  AND i.balance_due > 0;

-- Ocupación de sillas por día (KPI: tasa ≥ 85%)
CREATE OR REPLACE VIEW v_chair_occupancy AS
SELECT
    a.clinic_id,
    a.branch_id,
    a.chair_id,
    DATE(a.scheduled_at)                                        AS slot_date,
    COUNT(*)                                                    AS total_appointments,
    SUM(a.duration_minutes)                                     AS total_minutes_booked,
    COUNT(*) FILTER (WHERE a.status = 'COMPLETED')              AS completed,
    COUNT(*) FILTER (WHERE a.status = 'NO_SHOW')                AS no_shows,
    COUNT(*) FILTER (WHERE a.status = 'CANCELLED')              AS cancelled
FROM appointments a
WHERE a.chair_id IS NOT NULL
GROUP BY 1, 2, 3, 4;

-- Estado de agentes en las últimas 24h (Agent Control Plane)
CREATE OR REPLACE VIEW v_agent_status AS
SELECT
    at.clinic_id,
    at.agent_name,
    at.status,
    COUNT(*)                                                    AS task_count,
    ROUND(AVG(EXTRACT(EPOCH FROM (at.completed_at - at.started_at))), 2) AS avg_duration_secs,
    SUM(at.tokens_used)                                         AS total_tokens,
    ROUND(SUM(at.cost_usd)::NUMERIC, 4)                        AS total_cost_usd,
    COUNT(*) FILTER (WHERE at.escalation_info IS NOT NULL)      AS escalated_count
FROM  agent_tasks at
WHERE at.created_at > NOW() - INTERVAL '24 hours'
GROUP BY 1, 2, 3;

-- Stock bajo o crítico (InventoryAgent + alertas)
CREATE OR REPLACE VIEW v_low_stock_alerts AS
SELECT
    sl.clinic_id,
    sl.product_id,
    pr.name                                       AS product_name,
    pr.category,
    pr.is_critical,
    sl.location_id,
    sloc.name                                     AS location_name,
    sl.quantity,
    sl.available_qty,
    pr.min_stock,
    pr.reorder_point,
    pr.reorder_qty,
    CASE
        WHEN sl.available_qty <= 0             THEN 'STOCKOUT'
        WHEN sl.available_qty <= pr.min_stock  THEN 'CRITICAL'
        WHEN sl.available_qty <= pr.reorder_point THEN 'LOW'
        ELSE                                        'OK'
    END                                           AS alert_level
FROM  stock_levels sl
JOIN  products      pr   ON pr.id   = sl.product_id
JOIN  stock_locations sloc ON sloc.id = sl.location_id
WHERE sl.available_qty <= pr.reorder_point
  AND pr.is_active
  AND pr.deleted_at IS NULL;


-- ─────────────────────────────────────────────────────────────────────────────
-- FIN DEL SCHEMA — DentalOS v3.0.0
-- =============================================================================
