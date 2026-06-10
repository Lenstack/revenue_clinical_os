-- =============================================================================
-- Migration 000004 DOWN: Drop DB roles, policies, and disable RLS
-- =============================================================================

-- ── Drop DB roles (must drop owned objects first) ───────────────────────────
DROP OWNED BY dentalos_migrator CASCADE;
DROP OWNED BY dentalos_analytics CASCADE;
DROP OWNED BY dentalos_app CASCADE;

DROP ROLE IF EXISTS dentalos_migrator;
DROP ROLE IF EXISTS dentalos_analytics;
DROP ROLE IF EXISTS dentalos_app;

-- ── Drop RLS policies ───────────────────────────────────────────────────────
DROP POLICY IF EXISTS rls_outbox_events_clinic ON outbox_events;
DROP POLICY IF EXISTS rls_agent_memory_entries_clinic ON agent_memory_entries;
DROP POLICY IF EXISTS rls_agent_memory_clinic ON agent_memory;
DROP POLICY IF EXISTS rls_agent_tasks_clinic ON agent_tasks;

-- ── Disable RLS ────────────────────────────────────────────────────────────
ALTER TABLE outbox_events        DISABLE ROW LEVEL SECURITY;
ALTER TABLE agent_memory_entries DISABLE ROW LEVEL SECURITY;
ALTER TABLE agent_memory         DISABLE ROW LEVEL SECURITY;
ALTER TABLE agent_tasks          DISABLE ROW LEVEL SECURITY;
