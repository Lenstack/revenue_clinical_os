-- =============================================================================
-- Migration 000002 DOWN: Drop agent tables (reverse dependency order)
-- =============================================================================

DROP TABLE IF EXISTS agent_memory_entries CASCADE;
DROP TABLE IF EXISTS agent_memory CASCADE;
DROP TABLE IF EXISTS agent_tasks CASCADE;
