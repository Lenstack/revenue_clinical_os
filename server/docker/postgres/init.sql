-- DentalOS PostgreSQL initialization script
-- Run on first database creation

-- Extensions
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pgcrypto";
CREATE EXTENSION IF NOT EXISTS "pg_trgm";
CREATE EXTENSION IF NOT EXISTS "unaccent";
CREATE EXTENSION IF NOT EXISTS "vector";

-- Utility function: auto-update updated_at
CREATE OR REPLACE FUNCTION fn_set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Utility function: create updated_at trigger for a table
CREATE OR REPLACE FUNCTION fn_create_updated_at_trigger(p_table TEXT)
RETURNS VOID AS $$
BEGIN
    EXECUTE format(
        'CREATE TRIGGER trg_%s_updated_at
         BEFORE UPDATE ON %s
         FOR EACH ROW
         EXECUTE FUNCTION fn_set_updated_at()',
        p_table, p_table
    );
END;
$$ LANGUAGE plpgsql;

-- Utility function: create standard RLS policy for clinic isolation
CREATE OR REPLACE FUNCTION fn_create_clinic_rls_policy(p_table TEXT)
RETURNS VOID AS $$
BEGIN
    EXECUTE format(
        'CREATE POLICY tenant_isolation ON %s
         USING (clinic_id = current_setting(''app.clinic_id'')::uuid)',
        p_table
    );
END;
$$ LANGUAGE plpgsql;
