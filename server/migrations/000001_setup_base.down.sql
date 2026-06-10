-- =============================================================================
-- Migration 000001 DOWN: Drop ENUMs, Functions, Extensions (reverse order)
-- =============================================================================

-- ── 2. ENUMs ───────────────────────────────────────────────────────────────
DROP TYPE IF EXISTS outbox_status CASCADE;
DROP TYPE IF EXISTS agent_task_status CASCADE;
DROP TYPE IF EXISTS notification_channel CASCADE;
DROP TYPE IF EXISTS purchase_order_status CASCADE;
DROP TYPE IF EXISTS stock_movement_type CASCADE;
DROP TYPE IF EXISTS payment_method CASCADE;
DROP TYPE IF EXISTS invoice_status CASCADE;
DROP TYPE IF EXISTS booking_source CASCADE;
DROP TYPE IF EXISTS appointment_status CASCADE;
DROP TYPE IF EXISTS patient_status CASCADE;
DROP TYPE IF EXISTS user_role CASCADE;
DROP TYPE IF EXISTS clinic_status CASCADE;
DROP TYPE IF EXISTS clinic_plan CASCADE;

-- ── 1. UTILITY FUNCTIONS ───────────────────────────────────────────────────
DROP FUNCTION IF EXISTS fn_create_clinic_rls_policy(TEXT) CASCADE;
DROP FUNCTION IF EXISTS fn_create_updated_at_trigger(TEXT) CASCADE;
DROP FUNCTION IF EXISTS fn_set_updated_at() CASCADE;

-- ── 0. EXTENSIONS ──────────────────────────────────────────────────────────
-- Extensions are not dropped in down migrations as they may be shared
-- across databases. They are idempotent (CREATE IF NOT EXISTS).
