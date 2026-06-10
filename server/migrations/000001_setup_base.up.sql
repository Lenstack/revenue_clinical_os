-- =============================================================================
-- Migration 000001: Setup Base — Extensions, Utility Functions, ENUMs
-- =============================================================================

-- ── 0. EXTENSIONS ──────────────────────────────────────────────────────────
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";
CREATE EXTENSION IF NOT EXISTS "pg_trgm";
CREATE EXTENSION IF NOT EXISTS "unaccent";
CREATE EXTENSION IF NOT EXISTS "vector";

-- ── 1. UTILITY FUNCTIONS ───────────────────────────────────────────────────

-- Trigger: automatically set updated_at on row update
CREATE OR REPLACE FUNCTION fn_set_updated_at()
RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$;

-- Helper: register updated_at trigger on any table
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

-- Helper: create standard RLS policy for clinic_id-based multi-tenancy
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

-- ── 2. ENUMs ───────────────────────────────────────────────────────────────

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
