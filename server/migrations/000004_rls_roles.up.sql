-- =============================================================================
-- Migration 000004: RLS Enable + Policies + DB Roles
-- =============================================================================

-- ── ENABLE ROW LEVEL SECURITY on agent tables ───────────────────────────────
ALTER TABLE agent_tasks          ENABLE ROW LEVEL SECURITY;
ALTER TABLE agent_memory         ENABLE ROW LEVEL SECURITY;
ALTER TABLE agent_memory_entries ENABLE ROW LEVEL SECURITY;
ALTER TABLE outbox_events        ENABLE ROW LEVEL SECURITY;

-- ── Standard clinic_id-based RLS policies ───────────────────────────────────
SELECT fn_create_clinic_rls_policy('agent_tasks');
SELECT fn_create_clinic_rls_policy('agent_memory');

-- agent_memory_entries: policy via parent agent_memory clinic_id
CREATE POLICY rls_agent_memory_entries_clinic ON agent_memory_entries
    USING (
        memory_id IN (SELECT id FROM agent_memory WHERE clinic_id = current_setting('app.clinic_id', TRUE)::UUID)
        OR current_setting('app.role', TRUE) = 'SUPERADMIN'
    );

-- outbox_events: nullable clinic_id (platform events)
CREATE POLICY rls_outbox_events_clinic ON outbox_events
    USING (
        clinic_id IS NULL
        OR clinic_id = current_setting('app.clinic_id', TRUE)::UUID
        OR current_setting('app.role', TRUE) = 'SUPERADMIN'
    );

-- ── DB ROLES (Least Privilege) ──────────────────────────────────────────────
CREATE ROLE dentalos_app NOLOGIN NOBYPASSRLS;
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES    IN SCHEMA public TO dentalos_app;
GRANT USAGE, SELECT                  ON ALL SEQUENCES IN SCHEMA public TO dentalos_app;

CREATE ROLE dentalos_analytics NOLOGIN NOBYPASSRLS;
GRANT SELECT ON ALL TABLES IN SCHEMA public TO dentalos_analytics;

CREATE ROLE dentalos_migrator NOLOGIN;
GRANT ALL PRIVILEGES ON ALL TABLES    IN SCHEMA public TO dentalos_migrator;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO dentalos_migrator;
GRANT CREATE ON SCHEMA public                          TO dentalos_migrator;

-- Default privileges for future tables
ALTER DEFAULT PRIVILEGES IN SCHEMA public
    GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO dentalos_app;
ALTER DEFAULT PRIVILEGES IN SCHEMA public
    GRANT SELECT ON TABLES TO dentalos_analytics;
ALTER DEFAULT PRIVILEGES IN SCHEMA public
    GRANT USAGE, SELECT ON SEQUENCES TO dentalos_app;
